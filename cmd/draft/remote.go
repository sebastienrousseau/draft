// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/fetch"
)

// newFetchClient is the client remote sources are fetched with; a variable
// so tests can serve from loopback, which the real client refuses.
var newFetchClient = func(cfg config.Config) *fetch.Client {
	return &fetch.Client{UserAgent: "draft/" + cfg.Version}
}

// fetchTimeout bounds one fetch, a DOI lookup and its download together.
var fetchTimeout = fetch.RequestTimeout

// locateSources turns the source arguments into files: a path that exists
// is that file; otherwise an https URL, an arXiv identifier or a DOI is
// downloaded into the Sources directory. origins maps each downloaded file
// to the address it came from.
func locateSources(cfg config.Config, args []string) (paths []string, origins map[string]string, err error) {
	for _, arg := range args {
		path, err := resolveSource(cfg, arg)
		if err != nil {
			remote, ok := fetch.Parse(arg)
			if !ok {
				return nil, nil, err
			}
			if cfg.Offline {
				return nil, nil, fmt.Errorf("%s is not a file here, and --offline downloads nothing", arg)
			}
			f, ferr := fetchSource(cfg, remote)
			if ferr != nil {
				return nil, nil, fmt.Errorf("fetching %s: %w", arg, ferr)
			}
			fetchLog(fmt.Sprintf("draft: fetched %s to %s", arg, f.Path))
			if origins == nil {
				origins = map[string]string{}
			}
			path, origins[f.Path] = f.Path, f.URL
		}
		paths = append(paths, path)
	}
	return paths, origins, nil
}

func fetchSource(cfg config.Config, r fetch.Remote) (fetch.Fetched, error) {
	ctx, cancel := context.WithTimeout(context.Background(), fetchTimeout)
	defer cancel()
	f, err := newFetchClient(cfg).Fetch(ctx, r, cfg.SourcesDir)
	if errors.Is(err, context.DeadlineExceeded) {
		return f, fmt.Errorf("gave up after %s: %w", fetchTimeout, err)
	}
	return f, err
}

// fetchLog reports a download, so a run that reached the network says so.
var fetchLog = func(line string) { fmt.Fprintln(os.Stderr, line) }
