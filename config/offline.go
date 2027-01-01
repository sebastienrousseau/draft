// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"errors"
	"fmt"
	"net/url"
)

// applyOffline makes an offline run use Ollama wherever the engine was left
// to auto, which would otherwise pick an installed session provider and
// send the prompt off the machine. An engine chosen by name is left as it
// is, for OfflineConflicts to refuse rather than quietly replace.
func (c *Config) applyOffline() {
	if !c.Offline {
		return
	}
	for _, e := range []*string{&c.Engine, &c.ExtractEngine, &c.WriteEngine, &c.EditEngine} {
		if *e == EngineAuto {
			*e = EngineOllama
		}
	}
}

// OfflineConflicts names every setting an offline run cannot honour, all
// at once so they can be fixed together, or is nil. The sandbox stops
// helpers reaching the network; these are the requests draft itself would
// make.
func (c Config) OfflineConflicts() error {
	if !c.Offline {
		return nil
	}
	var errs []error
	addrs := []struct{ setting, addr string }{
		{"OLLAMA_HOST", c.OllamaHost},
		{"DRAFT_OCR_URL", c.OCR.URL},
	}
	for _, s := range []struct{ setting, name string }{
		{"--engine / DRAFT_ENGINE", c.Engine},
		{"--extract-engine / DRAFT_EXTRACT_ENGINE", c.ExtractEngine},
		{"--write-engine / DRAFT_WRITE_ENGINE", c.WriteEngine},
		{"DRAFT_EDIT_ENGINE", c.EditEngine},
	} {
		switch s.name {
		case "", EngineOllama, EngineRules:
		case EngineLocal:
			addrs = append(addrs, struct{ setting, addr string }{"DRAFT_LOCAL_URL", c.LocalURL})
		default:
			errs = append(errs, fmt.Errorf("%s is %s, which is not local; an offline run uses Ollama or %s", s.setting, s.name, EngineLocal))
		}
	}
	for _, s := range addrs {
		if !loopbackURL(s.addr) {
			errs = append(errs, fmt.Errorf("%s %s is not loopback", s.setting, s.addr))
		}
	}
	if c.References.Resolve {
		errs = append(errs, errors.New("--resolve-refs looks references up over the network; use --bib or --zotero"))
	}
	return errors.Join(errs...)
}

// loopbackURL reports whether addr is a URL on this machine's loopback.
func loopbackURL(addr string) bool {
	u, err := url.Parse(addr)
	return err == nil && isLoopback(u.Hostname())
}
