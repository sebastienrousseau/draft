#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Measure claim extraction offline and online, one factor at a time.

Each run drafts one paper with an empty claim cache and is stopped as soon as
its claims are verified, so a cell measures extraction alone: the time to the
`verified N claim(s), dropped M` line, those counts, and on macOS the model
runner's peak memory footprint (RSS omits MLX memory), the host's lowest free
memory and highest swap. Results go to results.jsonl, one line per run, and
--table turns them into the Markdown table docs/memory.md carries, so the
published numbers come from a file anyone can regenerate.

  make bench-offline PAPERS="a.pdf b.pdf"
  python3 scripts/bench-offline.py --draft bin/draft --out .gen/bench-offline \\
      --cells baseline,structured a.pdf b.pdf
  python3 scripts/bench-offline.py --table .gen/bench-offline/results.jsonl

A cell is a set of environment settings on top of the defaults. Cells that
name a model the Ollama server has not pulled are skipped and recorded so.
The online cell sends the papers to claude; leave it out to stay offline.

The llamacpp, mlxlm and omlx cells run draft's api:local engine against a
server you start first, with the same model as the Ollama cells (a 4-bit
Qwen3.5 4B), one at a time: llama-server and mlx_lm.server share port 8080.
They are opt-in; a cell whose server does not answer /v1/models is skipped,
and the model ID the server lists is recorded with each run. --local-url
points every local cell at another address.
It takes hours on an 8 GiB machine: run it with nothing else open.
"""
import argparse
import json
import os
import re
import shutil
import signal
import subprocess
import sys
import time
import urllib.request
from pathlib import Path

LOCAL = {"DRAFT_ENGINE": "ollama", "DRAFT_MODEL": "qwen3.5:4b"}
CELLS = {
    "baseline": dict(LOCAL, DRAFT_STRUCTURED_OUTPUT="0"),
    "structured": dict(LOCAL, DRAFT_STRUCTURED_OUTPUT="1", DRAFT_SENTENCE_PICKS="0"),
    "picks": dict(LOCAL, DRAFT_STRUCTURED_OUTPUT="1", DRAFT_SENTENCE_PICKS="1"),
    "qwen2b": dict(LOCAL, DRAFT_EXTRACT_MODEL="qwen3.5:2b", DRAFT_STRUCTURED_OUTPUT="0"),
    "ctx4096": dict(LOCAL, DRAFT_NUM_CTX="4096", DRAFT_STRUCTURED_OUTPUT="0"),
    "gemma4b": dict(LOCAL, DRAFT_EXTRACT_MODEL="gemma3:4b", DRAFT_STRUCTURED_OUTPUT="0"),
    "online": {"DRAFT_ENGINE": "claude"},
}
# The models that fit a third of an 8 GiB machine (DRAFT_MEMORY_BUDGET=1/3),
# each under the guard at a 4,096-token context: at 8,192 the guard stopped
# five of eight runs (2026-12-22), and llama3.2:3b alone loads 2.5 GB there
# against 1.8 GB at 4,096. Opt-in, like the servers.
BUDGET_MODELS = {
    "lfm12": "lfm2.5-thinking:1.2b",
    "qwen08": "qwen3.5:0.8b",
    "qwen2q4": "qwen3.5:2b-q4_K_M",
    "llama3b": "llama3.2:3b",
}
# Each OpenAI-compatible server's documented default address, and the
# process whose memory a run measures.
LOCAL_SERVERS = {
    "llamacpp": ("http://127.0.0.1:8080/v1", "llama-server"),
    "mlxlm": ("http://127.0.0.1:8080/v1", "mlx_lm"),
    "omlx": ("http://127.0.0.1:8000/v1", "omlx"),
}
OFFLINE_CELLS = [name for name in CELLS if name != "online"]
for _name, _model in BUDGET_MODELS.items():
    CELLS[_name] = {"DRAFT_ENGINE": "ollama", "DRAFT_MODEL": _model, "DRAFT_MEMORY_BUDGET": "1/3", "DRAFT_NUM_CTX": "4096"}
for _name, (_url, _) in LOCAL_SERVERS.items():
    CELLS[_name] = {"DRAFT_ENGINE": "api:local", "DRAFT_LOCAL_URL": _url}
CLAIMS_LINE = re.compile(r"verified (\d+) claim\(s\), dropped (\d+)")
COST_LINE = re.compile(r"extraction: (\d+) call\(s\)(?:, ([\d,]+) input token\(s\), ([\d,]+) output token\(s\))?")
SAMPLE_SECONDS = 5
# Ollama 0.40 runs an MLX model in "ollama runner" and a GGUF one in its
# bundled llama-server (internal/memguard.DefaultPattern).
OLLAMA_RUNNERS = "(ollama runner|llama-server) --model"


def claims_counts(stderr: str):
    """The verified and dropped counts, or None before extraction ends."""
    m = CLAIMS_LINE.search(stderr)
    return (int(m.group(1)), int(m.group(2))) if m else None


def extraction_cost(stderr: str):
    """Extraction's model calls, input and output tokens; None where absent."""
    m = COST_LINE.search(stderr)
    if not m:
        return None, None, None
    tokens = [int(g.replace(",", "")) if g else None for g in m.group(2, 3)]
    return int(m.group(1)), tokens[0], tokens[1]


def footprint_mb(text: str, key: str = "phys_footprint") -> int:
    """The footprint tool's figure for key, in MB; 0 when it is absent."""
    m = re.search(rf"^\s*{key}:\s*(\d+)\s*MB", text, re.MULTILINE)
    return int(m.group(1)) if m else 0


def free_percent(text: str):
    """memory_pressure -Q's free percentage, or None."""
    m = re.search(r"free percentage:\s*(\d+)%", text)
    return int(m.group(1)) if m else None


def swap_used_mb(text: str):
    """sysctl vm.swapusage's used figure in MB, or None."""
    m = re.search(r"used = ([\d.]+)M", text)
    return int(float(m.group(1))) if m else None


def missing_models(env: dict, pulled: set) -> list:
    """The Ollama models a cell names that the server has not pulled."""
    if env.get("DRAFT_ENGINE") != "ollama":
        return []
    wanted = {env.get("DRAFT_MODEL"), env.get("DRAFT_EXTRACT_MODEL")} - {None}
    return sorted(m for m in wanted if m not in pulled and m + ":latest" not in pulled)


def first_model(body: str):
    """The first model ID a /v1/models answer lists, or None."""
    try:
        data = json.loads(body).get("data") or []
    except (ValueError, AttributeError):
        return None
    return data[0].get("id") if data else None


def server_model(url: str):
    """The model the server at url has loaded, or None when it is not up."""
    try:
        with urllib.request.urlopen(url + "/models", timeout=5) as resp:
            return first_model(resp.read().decode())
    except (OSError, ValueError):
        return None


def local_cell(cell: str, url, probe=server_model):
    """A local server cell's settings, or None and why it is skipped."""
    url = url or LOCAL_SERVERS[cell][0]
    model = probe(url)
    if model is None:
        return None, f"{cell}: skipped, no server answering at {url}"
    return {"DRAFT_ENGINE": "api:local", "DRAFT_LOCAL_URL": url, "DRAFT_LOCAL_MODEL": model}, ""


def process_pattern(cell: str) -> str:
    """The process a cell's memory is read from: its server's, else Ollama's runner."""
    return LOCAL_SERVERS[cell][1] if cell in LOCAL_SERVERS else OLLAMA_RUNNERS


def table(rows: list) -> str:
    """The Markdown table of every run, a row per cell, papers side by side."""
    cells, papers = {}, []
    for r in rows:
        cells.setdefault(r["cell"], {})[r["paper"]] = r
        if r["paper"] not in papers:
            papers.append(r["paper"])

    def joined(runs, show):
        return "; ".join("not run" if r is None else show(r) for r in runs)

    def sum_of(field):
        return lambda r: "n/a" if r.get(field) is None else f"{r[field]:,}"

    def tokens(r):
        return "n/a" if r.get("in_tokens") is None else f"{r['in_tokens']:,}, {r['out_tokens']:,}"

    def rate(r):
        return "n/a" if not r.get("out_tokens") or not r.get("secs") else f"{r['out_tokens'] / r['secs']:.1f}"

    out = ["| Cell | Time (s) | Verified, dropped | Calls | Tokens in, out | Out tok/s | Peak (MB) | Free | Swap (MB) |",
           "| --- | --- | --- | --- | --- | --- | --- | --- | --- |"]
    for cell, by_paper in cells.items():
        runs = [by_paper.get(p) for p in papers]
        ran = [r for r in runs if r is not None]
        times = joined(runs, lambda r: ("stopped by the guard" if r.get("guard_stopped") else "failed")
                       if r["secs"] is None else f"{r['secs']:,}")
        counts = joined(runs, lambda r: "none" if r["verified"] is None else f"{r['verified']}, {r['dropped']}")
        frees = [r["min_free_pct"] for r in ran if r.get("min_free_pct") is not None]
        swaps = [r["max_swap_mb"] for r in ran if r.get("max_swap_mb") is not None]
        out.append(f"| {cell} | {times} | {counts} | {joined(runs, sum_of('calls'))} | {joined(runs, tokens)} | "
                   f"{joined(runs, rate)} | {joined(runs, sum_of('peak_mb'))} | "
                   f"{f'{min(frees)}%' if frees else 'n/a'} | {f'{max(swaps):,}' if swaps else 'n/a'} |")
    return "\n".join(out) + f"\n\nPapers, in order: {', '.join(papers)}.\n"


def capture(*cmd) -> str:
    try:
        return subprocess.run(cmd, capture_output=True, text=True, timeout=30, check=False).stdout
    except (OSError, subprocess.SubprocessError):
        return ""


def runner_footprint(key: str, pattern: str = "") -> int:
    """The model processes' memory in MB: per process, the larger of its
    footprint figure and its RSS, since MLX's memory shows only in the one
    and llama.cpp's memory-mapped weights only in the other."""
    pids = capture("pgrep", "-f", pattern or OLLAMA_RUNNERS).split()
    return sum(max(footprint_mb(capture("footprint", "-p", pid), key), rss_mb(capture("ps", "-o", "rss=", "-p", pid)))
               for pid in pids)


def rss_mb(text: str) -> int:
    """ps -o rss='s figure (KiB) in MB; 0 when absent."""
    return int(text.strip()) // 1024 if text.strip().isdigit() else 0


def unload_models():
    """Stop every loaded model, so a run's peak is its own."""
    for line in capture("ollama", "ps").splitlines()[1:]:
        if line.split():
            capture("ollama", "stop", line.split()[0])
    time.sleep(3)


def run_one(draft: str, cell: str, env: dict, paper: Path, out: Path) -> dict:
    """Draft paper under cell's settings until its claims are verified."""
    work = out / "runs" / cell / paper.stem
    shutil.rmtree(work, ignore_errors=True)
    (work / "drafts").mkdir(parents=True)
    unload_models()
    run_env = {k: v for k, v in os.environ.items() if not k.startswith("DRAFT_")}
    run_env.update(env, DRAFT_NO_CONFIG="1", DRAFT_CACHE_DIR=str(work / "cache"),
                   DRAFT_DRAFTS_DIR=str(work / "drafts"))
    args = [draft, "--print", "--force-new", "--out", str(work / "drafts"), str(paper)]
    if cell != "online":
        args.insert(1, "--offline")
    stderr_path = work / "stderr"
    start, secs, peak, low_free, high_swap = time.monotonic(), None, 0, None, None
    with open(work / "stdout", "w") as so, open(stderr_path, "w") as se:
        proc = subprocess.Popen(args, env=run_env, stdout=so, stderr=se)
        while proc.poll() is None:
            peak = max(peak, runner_footprint("phys_footprint", process_pattern(cell)))
            free = free_percent(capture("memory_pressure", "-Q"))
            swap = swap_used_mb(capture("sysctl", "vm.swapusage"))
            low_free = free if low_free is None or (free is not None and free < low_free) else low_free
            high_swap = swap if high_swap is None or (swap is not None and swap > high_swap) else high_swap
            if secs is not None:
                # One sample after the claims line, so the extraction cost
                # line that follows it is written before draft is stopped.
                proc.send_signal(signal.SIGINT)
            elif claims_counts(stderr_path.read_text()):
                secs = round(time.monotonic() - start)
                peak = max(peak, runner_footprint("phys_footprint_peak", process_pattern(cell)))
            time.sleep(SAMPLE_SECONDS)
    counts = claims_counts(stderr_path.read_text())
    calls, in_tokens, out_tokens = extraction_cost(stderr_path.read_text())
    guarded = "memory guard:" in stderr_path.read_text()
    return {"cell": cell, "paper": paper.stem, "env": env, "secs": secs,
            "verified": counts[0] if counts else None, "dropped": counts[1] if counts else None,
            "calls": calls, "in_tokens": in_tokens, "out_tokens": out_tokens, "guard_stopped": guarded,
            "peak_mb": peak or None, "min_free_pct": low_free, "max_swap_mb": high_swap}


def main(argv=None) -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--draft", default="bin/draft")
    ap.add_argument("--out", default=".gen/bench-offline")
    ap.add_argument("--cells", default=",".join(OFFLINE_CELLS),
                    help=f"comma-separated, from: {', '.join(CELLS)}")
    ap.add_argument("--local-url", help="address for the llamacpp, mlxlm and omlx cells")
    ap.add_argument("--table", metavar="RESULTS", help="print the table for a results.jsonl and stop")
    ap.add_argument("papers", nargs="*", type=Path)
    a = ap.parse_args(argv)
    if a.table:
        print(table([json.loads(line) for line in Path(a.table).read_text().splitlines() if line.strip()]))
        return 0
    unknown = [c for c in a.cells.split(",") if c not in CELLS]
    if unknown or not a.papers:
        ap.error(f"unknown cells {unknown}" if unknown else "name at least one paper")
    out = Path(a.out)
    out.mkdir(parents=True, exist_ok=True)
    pulled = {line.split()[0] for line in capture("ollama", "list").splitlines()[1:] if line.split()}
    with open(out / "results.jsonl", "a") as results:
        for cell in a.cells.split(","):
            env, why = CELLS[cell], ""
            if cell in LOCAL_SERVERS:
                env, why = local_cell(cell, a.local_url)
            elif missing_models(env, pulled):
                why = f"{cell}: skipped, not pulled: {', '.join(missing_models(env, pulled))}"
            if why:
                print(why, file=sys.stderr)
                continue
            for paper in a.papers:
                row = run_one(a.draft, cell, env, paper, out)
                results.write(json.dumps(row) + "\n")
                results.flush()
                print(f"{cell} {paper.stem}: {row['secs']} s, {row['verified']} verified, "
                      f"peak {row['peak_mb']} MB", file=sys.stderr)
    return 0


if __name__ == "__main__":
    sys.exit(main())
