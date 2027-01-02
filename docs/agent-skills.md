# Agent skills

Four shared skills cover distinct native Draft workflows:

| Skill             | Use                                                          |
| ----------------- | ------------------------------------------------------------ |
| `draft-article`   | Create a research draft from local source files.             |
| `draft-check`     | Audit an existing manuscript's references and support.       |
| `draft-factcheck` | Correct a saved native article set against archived sources. |
| `draft-review`    | Prepare verification and a human review view.                |

They retain draft maturity. Their validators check packaging and portability,
not whether an agent follows the instructions or improves on an unassisted
task. Promotion requires measured tasks with and without the skill on at least
two agents, including completion quality and token cost.

## Build a package

From a checkout, use the standard-library Python packager. It neither installs
an agent nor changes global configuration:

```sh
python3 scripts/package-agents.py --agent agy --out .gen/agents/agy
python3 scripts/package-agents.py --agent claude --out .gen/agents/claude
python3 scripts/package-agents.py --agent codex --out .gen/agents/codex
python3 scripts/package-agents.py --agent cursor --out .gen/agents/cursor
python3 scripts/package-agents.py --agent gemini --out .gen/agents/gemini
```

The destination must not exist. Inspect it before copying it into an actual
workspace. An interrupted write may leave a partial destination; a subsequent
run refuses to overwrite it. Keep any pre-existing agent configuration.

Each package copies the same four `SKILL.md` files, project licences and setup
notes. The layouts are `skills/` with `.claude-plugin/plugin.json` for Claude,
`.agents/skills/` for Codex, `.cursor/skills/` for Cursor and `.gemini/skills/`
for Gemini. agy uses `skills/`, `.antigravity-plugin/plugin.json` and the
native `mcp_config.json` declaration. Agent versions and surfaces differ; an expected
directory layout
is not evidence that a particular installed agent loaded it.

Three were seen listing all four skills, each in a folder that held nothing but
the package, on 2026-12-30: Claude Code 2.1.358 (`claude --plugin-dir <package>`),
codex-cli 0.175.0 and agy, both from `.agents/skills/` in the working folder. agy
did not list them from its own package laid in that folder: install that one as a
plugin. Cursor and Gemini were not tried.

The Claude manifest declares `draft serve --root .` over stdio. Its root is
the host's working directory. Review that directory before enabling the MCP
server. The agy package declares the same confined server through its native MCP
configuration. The remaining packages do not register MCP servers. No package adds
hooks or
grants tools to a Draft provider. The installed Draft CLI and the requested
provider remain prerequisites. Check that the installed `draft --help` lists
`factcheck` before using the saved-set correction workflow.

## Check sources and copied bytes

`make docs-lint` validates all four shared sources and runs the packaging
contracts. Its `agent-cover` target uses Python's standard-library tracer and
rejects any unexecuted packager line or an empty profile. Each run recreates
the generated coverage directory so stale results cannot pass. To validate
without writing a package:

```sh
python3 scripts/package-agents.py --agent claude --check
python3 scripts/test_package_agents.py
```

The authored frontmatter uses a deliberately small YAML subset: a plain
kebab-case `name`, JSON-quoted string fields, and a flat `metadata` map of
JSON-quoted strings. Agent-specific fields and command expansion stay out of
the shared source. Description and body bounds apply before any output is
created. The validator rejects duplicate fields, aliases, tags, invalid
maturity, missing skills, symlinks and unexpected plugin hooks or commands.

`draft-agent-package.json` records per-file SHA-256 digests, the source commit
and whether it was modified. Version metadata comes from `CITATION.cff`.
Only an unmodified tree at that exact release tag uses a release version;
other trees add a development suffix, and a source archive without Git says
`unversioned`. This inventory detects changed bytes against its recorded
values. It does not authenticate the producer or replace signed release
artifacts and provenance.

Native checks must record the agent version and its observed skill names.
Claude's strict plugin validator and Codex's prompt renderer can inspect
discovery without invoking a model. Cursor and Gemini need their own loader
observations; neither static package tests nor another agent's result supplies
that evidence. No directory submission or public listing is implied.

## Native agy verification

The maintainer selected the installed agy 1.5.30 integration. Its strict
native plugin validator discovers all four skills and the confined MCP server
from the generated agy package, with zero errors and zero warnings. It notes
that the package has no logo and will use the generic icon. The Claude
manifest alone does not load natively in agy; its MCP field is translated
into `mcp_config.json` from the shared source definition.

This is a native loader observation. It does not establish agent task quality,
measured skill benefit or the loader behaviour of Cursor or Gemini.
