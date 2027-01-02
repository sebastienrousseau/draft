// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"fmt"
	"os"
	"strings"
)

// Memory profile names (plan item P1.50, decision D19 option A).
const (
	ProfileTight  = "tight"
	Profile8GB    = "8gb"
	Profile16GB   = "16gb"
	Profile32GB   = "32gb"
	ProfileLegacy = "legacy"
)

// Memory thresholds in bytes for profile recommendation. Firmware reserves a
// slice of physical RAM on unified-memory machines, so 8 GiB hosts report a
// little below 8<<30 and 7.5 GiB maps to 8gb.
const (
	tightBudgetCeiling = (3 << 30) + (256 << 20)
	tightRAMCeiling    = 4 << 30
	eightGBCeiling     = 12 << 30
	sixteenGBCeiling   = 24 << 30
	// OlmOCRRecommendedRAM is the minimum physical memory below which local
	// olmOCR swaps heavily on unified memory (ADR 0020, docs/memory.md).
	OlmOCRRecommendedRAM = 16 << 30
	// MinFreeLocalRAM is the free-memory floor below which --doctor warns
	// before starting a local run (plan item P1.57).
	MinFreeLocalRAM = (3 << 29) // 1.5 GiB
)

// Profile describes a local-inference configuration sized to a memory tier.
type Profile struct {
	Name         string
	ExtractModel string
	WriteModel   string
	EditModel    string
	// Digest records the Ollama model digest measured on the reference host,
	// or "" when the tier falls back to an installed model.
	Digest string
	// FallbackModel is used when the primary model is not pulled on Ollama
	// and FallbackModel is (D19 option A).
	FallbackModel string
	ContextLength int
	Evidence      string
}

var builtinProfiles = []Profile{
	{
		Name:          ProfileTight,
		ExtractModel:  "qwen3.5:2b-q4_K_M",
		WriteModel:    "qwen3.5:2b-q4_K_M",
		EditModel:     "qwen3.5:2b-q4_K_M",
		FallbackModel: DefaultOllamaModel,
		ContextLength: 4096,
		Evidence:      "docs/bench/budget-2026-12-22.jsonl (under 1/3 of 8 GiB)",
	},
	{
		Name:          Profile8GB,
		ExtractModel:  DefaultExtractModel,
		WriteModel:    DefaultOllamaModel,
		EditModel:     DefaultEditModel,
		Digest:        "7f3251fa6878",
		ContextLength: 4096,
		Evidence:      "docs/bench/offline-2026-12-22.jsonl (MacBook Neo 8 GiB)",
	},
	{
		Name:          Profile16GB,
		ExtractModel:  "qwen3.5:9b",
		WriteModel:    "qwen3.5:9b",
		EditModel:     "qwen3.5:9b",
		FallbackModel: DefaultOllamaModel,
		ContextLength: DefaultContextLen,
		Evidence:      "not measured: a 6.6 GB model, chosen by size (falls back to an installed qwen3.5:4b)",
	},
	{
		Name:          Profile32GB,
		ExtractModel:  "qwen3.5:27b",
		WriteModel:    "qwen3.5:27b",
		EditModel:     "qwen3.5:27b",
		FallbackModel: DefaultOllamaModel,
		ContextLength: DefaultContextLen,
		Evidence:      "not measured: a 17.5 GB model, chosen by size (falls back to an installed qwen3.5:4b)",
	},
	{
		Name:          ProfileLegacy,
		ExtractModel:  "gemma3:4b",
		WriteModel:    "gemma3:4b",
		EditModel:     "gemma3:4b",
		ContextLength: DefaultContextLen,
		Evidence:      "pre-0.0.61 default model",
	},
}

// Profiles returns a copy of the built-in memory profiles.
func Profiles() []Profile {
	return append([]Profile(nil), builtinProfiles...)
}

// LookupProfile finds a profile by name (case-insensitive).
func LookupProfile(name string) (Profile, error) {
	key := strings.ToLower(strings.TrimSpace(name))
	for _, p := range builtinProfiles {
		if p.Name == key {
			return p, nil
		}
	}
	return Profile{}, fmt.Errorf("unknown profile %q (want tight, 8gb, 16gb, 32gb or legacy)", name)
}

// ProfileForMemory chooses the local profile recommended for totalBytes of
// physical RAM and an optional budgetBytes memory ceiling (0 means none).
func ProfileForMemory(totalBytes, budgetBytes uint64) Profile {
	if (budgetBytes > 0 && budgetBytes <= tightBudgetCeiling) || (totalBytes > 0 && totalBytes <= tightRAMCeiling) {
		p, _ := LookupProfile(ProfileTight)
		return p
	}
	if totalBytes <= eightGBCeiling {
		p, _ := LookupProfile(Profile8GB)
		return p
	}
	if totalBytes <= sixteenGBCeiling {
		p, _ := LookupProfile(Profile16GB)
		return p
	}
	p, _ := LookupProfile(Profile32GB)
	return p
}

// ResolveProfileModel picks p's model when pulled (or when pulled is empty),
// falling back to p.FallbackModel when the fallback is pulled and the primary
// is not.
func ResolveProfileModel(wanted, fallback string, pulled []string) (model string, fellBack bool) {
	if len(pulled) == 0 || fallback == "" || modelPulled(wanted, pulled) {
		return wanted, false
	}
	if modelPulled(fallback, pulled) {
		return fallback, true
	}
	return wanted, false
}

func modelPulled(name string, pulled []string) bool {
	for _, p := range pulled {
		if p == name || p == name+":latest" || strings.TrimSuffix(p, ":latest") == name {
			return true
		}
	}
	return false
}

// applyProfile overlays a named --profile / DRAFT_PROFILE onto c for any stage
// whose model or context length was not set explicitly by a flag, environment
// variable or config file.
func (c *Config) applyProfile(flags Flags, fc fileConfig) {
	raw := firstNonEmpty(flags.Profile, firstNonEmpty(os.Getenv("DRAFT_PROFILE"), fc.get("profile", "")))
	if raw == "" {
		return
	}
	p, err := LookupProfile(raw)
	if err != nil {
		c.ProfileErr = err
		return
	}
	c.Profile = p.Name
	c.ProfileFallback = p.FallbackModel
	if !modelExplicit("DRAFT_WRITE_MODEL", "write-model", fc) {
		c.OllamaModel = p.WriteModel
	}
	if !modelExplicit("DRAFT_EXTRACT_MODEL", "extract-model", fc) {
		c.ExtractModel = p.ExtractModel
	}
	if !modelExplicit("DRAFT_EDIT_MODEL", "edit-model", fc) {
		c.EditModel = p.EditModel
	}
	if flags.ContextLength == 0 && strings.TrimSpace(os.Getenv("DRAFT_NUM_CTX")) == "" {
		c.ContextLength = p.ContextLength
	}
}

func modelExplicit(stageEnv, fileKey string, fc fileConfig) bool {
	return strings.TrimSpace(os.Getenv(stageEnv)) != "" ||
		strings.TrimSpace(os.Getenv("DRAFT_MODEL")) != "" ||
		fc.get(fileKey, "") != ""
}

// Entailment modes (plan item P2.3).
const (
	EntailmentNone  = ""
	EntailmentLocal = "local"
)

func (c *Config) applyRefineAndEntailment(warn func(string, ...any), flags Flags, fc fileConfig) {
	c.Refine = envInt(warn, "DRAFT_REFINE", 0, 0, 4)
	if flags.Refine != 0 {
		c.Refine = flagInt(warn, "--refine", flags.Refine, c.Refine, 0, 4)
	}
	raw := strings.ToLower(strings.TrimSpace(firstNonEmpty(flags.Entailment, firstNonEmpty(os.Getenv("DRAFT_ENTAILMENT"), fc.get("entailment", "")))))
	switch raw {
	case "", "none", "off":
		c.Entailment = EntailmentNone
	case EntailmentLocal:
		c.Entailment = EntailmentLocal
	default:
		c.EntailmentErr = fmt.Errorf("unknown entailment mode %q (want local or none)", raw)
	}
}
