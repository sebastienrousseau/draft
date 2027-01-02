// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
)

//go:embed profiles/*.json
var profileFS embed.FS

// ProfileMaxAgeDays is how old a check of a venue's policy may be.
const ProfileMaxAgeDays = 180

// VenueProfile describes one venue's AI-disclosure policy metadata.
type VenueProfile struct {
	Venue     string `json:"venue"`
	Name      string `json:"name"`
	PolicyURL string `json:"policy_url"`
	Checked   string `json:"checked"`
	Heading   string `json:"heading"`
	Guidance  string `json:"guidance"`
}

// VenueNames returns the supported venue profile identifiers in stable order.
func VenueNames() []string {
	return []string{"acl", "eu-art50", "iclr", "journal", "neurips"}
}

// LoadVenueProfile loads an embedded venue disclosure profile by identifier.
func LoadVenueProfile(venue string) (VenueProfile, error) {
	key := strings.ToLower(strings.TrimSpace(venue))
	if !slices.Contains(VenueNames(), key) {
		return VenueProfile{}, fmt.Errorf("unknown venue %q (want one of: %s)", venue, strings.Join(VenueNames(), ", "))
	}
	raw, _ := profileFS.ReadFile("profiles/" + key + ".json")
	var p VenueProfile
	_ = json.Unmarshal(raw, &p)
	return p, nil
}

// ProfileFreshAt reports whether p.Checked is a valid YYYY-MM-DD date not
// older than ProfileMaxAgeDays relative to ref and not more than 24h after ref.
func ProfileFreshAt(p VenueProfile, ref time.Time) error {
	checked, err := time.Parse("2006-01-02", p.Checked)
	if err != nil {
		return fmt.Errorf("venue %s: invalid checked date %q: %w", p.Venue, p.Checked, err)
	}
	age := ref.UTC().Sub(checked.UTC())
	if age > ProfileMaxAgeDays*24*time.Hour {
		return fmt.Errorf("venue %s: policy checked on %s is older than 180 days", p.Venue, p.Checked)
	}
	if age < -24*time.Hour {
		return fmt.Errorf("venue %s: policy checked date %s is in the future", p.Venue, p.Checked)
	}
	return nil
}

// Disclose renders venue-tailored AI-use disclosure prose from a manifest and
// its CheckReport. Every recorded stage, engine, model, reader, refinement
// pass, citation-resolution status and human review is named explicitly.
func Disclose(venue string, manifest []byte, report CheckReport) (string, error) {
	prof, err := LoadVenueProfile(venue)
	if err != nil {
		return "", err
	}
	if len(report.Problems) > 0 {
		return "", fmt.Errorf("cannot build disclosure from damaged manifest: %s", strings.Join(report.Problems, "; "))
	}
	rounds := readRefineRounds(manifest)
	discModel := readDisclosureModel(manifest)

	var b strings.Builder
	fmt.Fprintf(&b, "## %s\n\n", prof.Heading)
	fmt.Fprintf(&b, "%s\n\n", stageParagraph(report, discModel, rounds))
	fmt.Fprintf(&b, "%s\n\n", referenceParagraph(report.Grounding))
	fmt.Fprintf(&b, "%s\n\n", reviewParagraph(report))
	fmt.Fprintf(&b, "Policy reference: %s (%s, checked %s). %s\n", prof.Name, prof.PolicyURL, prof.Checked, prof.Guidance)
	return b.String(), nil
}

func stageParagraph(r CheckReport, discModel string, rounds []RefineRound) string {
	g := r.Grounding
	gen := strings.TrimSpace(r.Generator.Name + " " + r.Generator.Version)
	if gen == "" {
		gen = "draft"
	}
	var stages []string
	stages = append(stages, extractionStage(g), writingStage(g, discModel))
	if g.Reader != "" || g.ReaderModel != "" {
		stages = append(stages, readerStage(g))
	}
	if len(rounds) > 0 {
		stages = append(stages, refineStage(rounds))
	}
	mode := "online or standard session mode"
	if g.Offline {
		mode = "enforced offline mode (--offline)"
	}
	noModel := ""
	if RuleMade(r.SourceType) {
		noModel = " No trained model was used: rules chose sentences of the source."
	}
	return fmt.Sprintf(
		"This manuscript was prepared with %s in %s across the following stages: %s.%s Grounding verification linked %d of %d prose sentence(s) to %d verbatim quote-checked source claim(s).",
		gen, mode, strings.Join(stages, "; "), noModel, g.Attributed, g.Sentences, len(g.Claims),
	)
}

func extractionStage(g Grounding) string {
	if len(g.ExtractedBy) == 0 {
		return "claim extraction (engine and model not recorded in this manifest)"
	}
	return "claim extraction via " + strings.Join(g.ExtractedBy, ", ")
}

// refineStage counts the refinement rounds and names what proposed them.
func refineStage(rounds []RefineRound) string {
	var by []string
	for _, r := range rounds {
		by = uniqueNonEmpty(append(by, strings.Trim(r.Engine+"/"+r.Model, "/"))...)
	}
	via := ""
	if len(by) > 0 {
		via = " via " + strings.Join(by, ", ")
	}
	return fmt.Sprintf("gated critique-and-edit refinement%s (%d recorded round(s))", via, len(rounds))
}

func writingStage(g Grounding, discModel string) string {
	models := uniqueNonEmpty(g.Model, discModel)
	engineName := g.Engine
	if engineName == "" {
		engineName = "unspecified-engine"
	}
	if len(models) == 0 {
		return fmt.Sprintf("drafting via engine %s (model unspecified)", engineName)
	}
	return fmt.Sprintf("drafting via engine %s (model %s)", engineName, strings.Join(models, ", "))
}

func readerStage(g Grounding) string {
	reader := g.Reader
	if reader == "" {
		reader = "unspecified-reader"
	}
	if g.ReaderModel != "" {
		return fmt.Sprintf("source reading via %s (vision model %s)", reader, g.ReaderModel)
	}
	return fmt.Sprintf("source reading via %s", reader)
}

func referenceParagraph(g Grounding) string {
	if len(g.References) == 0 {
		return "Citations: no external cited references were recorded in the manifest; claims rest directly on the input source document(s)."
	}
	verified := 0
	var resolvers []string
	for _, ref := range g.References {
		if ref.Status == "resolved" || ref.Resolver != "" {
			verified++
		}
		if ref.Resolver != "" && !slices.Contains(resolvers, ref.Resolver) {
			resolvers = append(resolvers, ref.Resolver)
		}
	}
	slices.Sort(resolvers)
	unchecked := len(g.References) - verified
	via := ""
	if len(resolvers) > 0 {
		via = " via " + strings.Join(resolvers, ", ")
	}
	return fmt.Sprintf("Citations: %d of %d cited reference(s) resolved against authoritative records%s; %d unchecked.", verified, len(g.References), via, unchecked)
}

func reviewParagraph(r CheckReport) string {
	oversight := r.Oversight
	if oversight == "" {
		oversight = "unrecorded"
	}
	if r.Review == nil {
		return fmt.Sprintf("Human oversight: C2PA oversight level is %s; no human review attestation (draft --attest) is recorded in the manifest.", oversight)
	}
	all := append([]Review{*r.Review}, r.Review.Earlier...)
	parts := make([]string, 0, len(all))
	for _, rv := range all {
		who := rv.Reviewer
		if rv.Role != "" {
			who += " (" + rv.Role + ")"
		}
		parts = append(parts, fmt.Sprintf("%s at %s", who, rv.When))
	}
	state := "covers the current text"
	if !r.ReviewMatches {
		state = "recorded on an earlier revision"
	}
	return fmt.Sprintf("Human oversight: C2PA oversight level is %s; attested by %s (%s).", oversight, strings.Join(parts, ", "), state)
}

func readRefineRounds(manifest []byte) []RefineRound {
	var mf manifestFile
	if json.Unmarshal(manifest, &mf) != nil {
		return nil
	}
	for _, a := range mf.Assertions {
		if a.Label != RefineLabel {
			continue
		}
		var data struct {
			Rounds []RefineRound `json:"rounds"`
		}
		if json.Unmarshal(a.Data, &data) == nil {
			return data.Rounds
		}
	}
	return nil
}

func readDisclosureModel(manifest []byte) string {
	var mf manifestFile
	if json.Unmarshal(manifest, &mf) != nil {
		return ""
	}
	for _, a := range mf.Assertions {
		if a.Label != AIDisclosureLabel {
			continue
		}
		var d AIDisclosure
		if json.Unmarshal(a.Data, &d) == nil {
			return d.ModelName
		}
	}
	return ""
}

func uniqueNonEmpty(vals ...string) []string {
	var out []string
	for _, v := range vals {
		v = strings.TrimSpace(v)
		if v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}
