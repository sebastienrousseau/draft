// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	bench "github.com/sebastienrousseau/draft/bench/check"
	nativecheck "github.com/sebastienrousseau/draft/check"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
)

func prepare(ctx context.Context, o settings, stderr io.Writer) ([]byte, error) {
	catalogue := []byte(bench.DefaultSources())
	var err error
	if o.sources != "" {
		catalogue, err = readFile(o.sources)
		if err != nil {
			return nil, err
		}
	}
	sources, err := bench.LoadSources(bytes.NewReader(catalogue))
	if err != nil {
		return nil, err
	}
	cache := bench.NewInputCache(filepath.Join(o.cache, "inputs"), nil)
	var cases []bench.Case
	for _, source := range sources {
		if source.Blocked != "" {
			fmt.Fprintf(stderr, "%s: blocked: %s\n", source.Name, source.Blocked)
			continue
		}
		rows, err := bench.Prepare(ctx, source, cache.Read)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", source.Name, err)
		}
		fmt.Fprintf(stderr, "%s: %d eligible cases before sampling\n", source.Name, len(rows))
		cases = append(cases, rows...)
	}
	selected, err := bench.Select(cases, o.limit)
	if err != nil {
		return nil, err
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("no licensed cases selected")
	}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	for _, c := range selected {
		_ = encoder.Encode(c) // Flat cases encode into an infallible bytes.Buffer.
	}
	return out.Bytes(), nil
}

func measure(ctx context.Context, o settings) ([]byte, error) {
	cases := bench.Synthetic()
	if o.cases != "" {
		data, err := readFile(o.cases)
		if err != nil {
			return nil, err
		}
		cases, err = bench.Load(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
	}
	options, err := registry(o, cases)
	if err != nil {
		return nil, err
	}
	backend, err := setSupporter(&options, o.backend)
	if err != nil {
		return nil, err
	}
	cache := bench.NewInputCache(filepath.Join(o.cache, "inputs"), nil)
	report, err := bench.Run(ctx, cases, options, cache.Read, o.registry+"/v1+"+backend)
	if err != nil {
		return nil, err
	}
	return encodeReport(report)
}
func registry(o settings, cases []bench.Case) (nativecheck.Options, error) {
	if err := recordingFlags(o); err != nil {
		return nativecheck.Options{}, err
	}
	switch o.registry {
	case "live":
		return liveRegistry(o, cases)
	case "synthetic":
		for _, c := range cases {
			if !strings.HasPrefix(c.Source, "synthetic@") {
				return nativecheck.Options{}, fmt.Errorf("outside references require the live registry")
			}
		}
		return bench.SyntheticOptions(), nil
	default:
		return nativecheck.Options{}, fmt.Errorf("unknown registry %q", o.registry)
	}
}

// recordingFlags rejects -record and -openalex where they mean nothing.
func recordingFlags(o settings) error {
	if o.record && o.openAlex == "" {
		return fmt.Errorf("-record needs -openalex, the directory to record into")
	}
	if o.openAlex != "" && o.registry != "live" {
		return fmt.Errorf("-openalex replays the live registry; it needs -registry live")
	}
	return nil
}

// liveRegistry asks the public registries, OpenAlex from its recordings
// when -openalex names them.
func liveRegistry(o settings, cases []bench.Case) (nativecheck.Options, error) {
	for _, c := range cases {
		if strings.HasPrefix(c.Source, "synthetic@") {
			return nativecheck.Options{}, fmt.Errorf("authored references must not be sent to public registries")
		}
	}
	options := bench.LiveOptions(filepath.Join(o.cache, "responses"), nil)
	if o.openAlex != "" {
		options = bench.UseOpenAlexRecordings(options, bench.Recordings{Dir: o.openAlex}, o.record)
	}
	return options, nil
}
func setSupporter(options *nativecheck.Options, name string) (string, error) {
	if name == "verbatim" {
		options.Supporter = bench.VerbatimProposer{}
		return "verbatim/v1", nil
	}
	cfg := config.Load(config.Flags{})
	cfg.Engine = name
	cfg.EditEngine = name
	cfg.NoFallback = true
	if name == "" || name == "auto" {
		return "", fmt.Errorf("benchmark backend must be explicit")
	}
	if err := engine.Validate(cfg); err != nil {
		return "", err
	}
	if err := engine.CheckInstalled(cfg); err != nil {
		return "", err
	}
	selected := engine.ChainFor(cfg, engine.KindEdit)[0]
	options.Supporter = bench.EngineProposer{Engine: selected}
	model := engine.ResolveModel(cfg, selected)
	if selected.Name() == "ollama" {
		model = cfg.EditModel
	}
	model = strings.ReplaceAll(model, " ", "-")
	return selected.Name() + "/" + model, nil
}
func compare(o settings) error {
	old, err := readReport(o.baseline)
	if err != nil {
		return err
	}
	now, err := readReport(o.current)
	if err != nil {
		return err
	}
	return bench.Compare(now, old)
}
func readReport(path string) (bench.SuiteReport, error) {
	var report bench.SuiteReport
	data, err := readFile(path)
	if err != nil {
		return report, err
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&report); err != nil {
		return report, err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return report, fmt.Errorf("expected one report")
	}
	return report, nil
}
func encodeReport(r bench.SuiteReport) ([]byte, error) {
	data, err := json.MarshalIndent(r, "", "  ")
	return append(data, '\n'), err
}
func readFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, (32<<20)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > 32<<20 {
		return nil, fmt.Errorf("benchmark input exceeds 32 MiB")
	}
	return data, nil
}
