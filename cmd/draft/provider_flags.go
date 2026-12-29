// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"flag"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/pdf"
)

// Both drafting entry points share provider selection and restrictions.
func addProviderFlags(fs *flag.FlagSet, values *config.Flags) {
	fs.StringVar(&values.Engine, "engine", "", "backend: auto (default), ollama, a provider name, or api:<provider>")
	fs.StringVar(&values.ExtractEngine, "extract-engine", "", "backend for claim extraction (default: --engine)")
	fs.StringVar(&values.WriteEngine, "write-engine", "", "backend for writing the article (default: --engine)")
	fs.StringVar(&values.Reader, "reader", "", "document reader: "+pdf.ReaderList())
	fs.StringVar(&values.Model, "model", "", "session-provider model override (e.g. opus)")
	fs.StringVar(&values.Profile, "profile", "", "local memory profile: tight, 8gb, 16gb, 32gb or legacy")
	fs.BoolVar(&values.NoFallback, "no-fallback", false, "stop at the first engine's failure instead of falling back to the next")
	fs.BoolVar(&values.Offline, "offline", false, "run with no network: Ollama on loopback only, every helper sandboxed; refuse anything that needs the network")
}
