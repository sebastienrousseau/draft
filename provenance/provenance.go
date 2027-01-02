// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package provenance turns a finished article and its verified claim ledger
// into artefacts a reader can check: a per-sentence attribution that names
// which claims each sentence rests on, and a C2PA manifest definition that
// binds the article, its sources, its ledger and the backend that wrote it.
//
// The ledger already proves the article as a whole is grounded. What it
// cannot show is which claim backs sentence 14, or that the file a reader is
// holding is the one the ledger was verified against. Attribution answers the
// first; the manifest answers the second, once a publisher signs it.
//
// Attribution is computed after the fact from the text alone, deterministic
// and model-free: a sentence is tied to a claim when they share a number and
// a content word, or enough content words that the overlap is not chance.
// It is evidence of provenance, not proof of it, and it says so in its own
// field names.
package provenance

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/data"
	"github.com/sebastienrousseau/draft/rules"
)

// Schema versions the attribution and grounding-assertion shapes. Bump it
// when a field changes meaning or disappears, never for a pure addition.
const Schema = 1

// Claim is a verified claim with the identifier attribution refers to it by.
type Claim struct {
	ID       string `json:"id"`
	Claim    string `json:"claim"`
	Quote    string `json:"quote"`
	Type     string `json:"type,omitempty"`
	Strength string `json:"strength,omitempty"`
}

// Sentence is one sentence of the article body and the claims it rests on.
type Sentence struct {
	Index int    `json:"index"`
	Text  string `json:"text"`
	// Start and End are byte offsets into the body the attribution was
	// computed over, so a tool can highlight the sentence in place.
	Start int `json:"start"`
	End   int `json:"end"`
	// Claims lists the identifiers of the claims this sentence draws on,
	// strongest evidence first. Empty means the sentence is framing,
	// transition or structure rather than a fact.
	Claims []string `json:"claims,omitempty"`
	// Evidence is how the attribution was made: "number" when the sentence
	// and claim share a figure and a content word, "lexical" when they share
	// enough content words. Empty when unattributed.
	Evidence string `json:"evidence,omitempty"`
	// UngroundedNumbers lists figures in the sentence that appear in no
	// verified claim at all. It is the same signal --strict-numbers fails a
	// draft on, reported per sentence rather than per article.
	UngroundedNumbers []string `json:"ungrounded_numbers,omitempty"`
	// Sources names the sources the sentence's claims come from, when the
	// ledger draws on more than one (--merge): a sentence that rests on two
	// papers lists both. Empty for a single-source article.
	Sources []string `json:"sources,omitempty"`
}

// Attribution is the per-sentence map from article to ledger.
type Attribution struct {
	Schema        int        `json:"schema"`
	ArticleSHA256 string     `json:"article_sha256"`
	Sentences     []Sentence `json:"sentences"`
	Claims        []Claim    `json:"claims"`
	// Attributed and Unattributed count sentences with and without a claim.
	// Framing and transitions are expected to be unattributed; a low
	// attributed count on a long article is worth a look, not a failure.
	Attributed   int `json:"attributed"`
	Unattributed int `json:"unattributed"`
	// SentencesWithUngroundedNumbers counts sentences carrying a figure no
	// claim contains.
	SentencesWithUngroundedNumbers int `json:"sentences_with_ungrounded_numbers"`
	// Citations link sentences to the references they cite. Omitted when
	// the article cites none, so older attributions read alike.
	Citations []Citation `json:"citations,omitempty"`
}

// ClaimID is the stable identifier of a verified claim: "c" followed by the
// first ten hex digits of the SHA-256 of its normalised quote. Two ledgers
// that verified the same quote name it the same way, and a reader with the
// ledger can recompute it.
func ClaimID(rec claims.Record) string {
	return claims.QuoteID(rec.SourceQuote)
}

// Claims assigns identifiers to a ledger, in ledger order.
func Claims(records []claims.Record) []Claim {
	out := make([]Claim, 0, len(records))
	for _, rec := range records {
		out = append(out, Claim{ID: ClaimID(rec), Claim: rec.Claim, Quote: rec.SourceQuote, Type: rec.Type, Strength: rec.Strength})
	}
	return out
}

// Attribute maps every prose sentence of body to the claims it rests on.
func Attribute(body string, records []claims.Record) Attribution {
	return attribute(body, records, nil)
}

// attribute attributes body; markers, when set, matches the citations draft
// rendered in it, so they are not read as stated numbers.
func attribute(body string, records []claims.Record, markers *regexp.Regexp) Attribution {
	cited := markers != nil
	sum := sha256.Sum256([]byte(body))
	att := Attribution{Schema: Schema, ArticleSHA256: hex.EncodeToString(sum[:]), Claims: Claims(records)}
	index, allNumbers := indexClaims(records)
	for _, span := range sentences(proseOf(body, cited)) {
		s := attributeSentence(span, index, allNumbers, markers)
		s.Index = len(att.Sentences)
		att.count(s)
		att.Sentences = append(att.Sentences, s)
	}
	addSources(att.Sentences, records)
	return att
}

// indexed is a claim as attribution compares sentences with it.
type indexed struct {
	id      string
	tokens  map[string]bool
	numbers map[string]bool
}

// hit is a claim a sentence rests on, scored.
type hit struct {
	id       string
	score    int
	evidence string
}

// indexClaims indexes each claim's words and numbers, and returns every
// number any claim states.
func indexClaims(records []claims.Record) ([]indexed, map[string]bool) {
	index := make([]indexed, 0, len(records))
	allNumbers := map[string]bool{}
	for _, rec := range records {
		nums := claims.Numbers(rec.SourceQuote)
		for n := range claims.Numbers(rec.Claim) {
			nums[n] = true
		}
		for n := range nums {
			allNumbers[n] = true
		}
		index = append(index, indexed{id: ClaimID(rec), tokens: tokens(rec.Claim + " " + rec.SourceQuote), numbers: nums})
	}
	return index, allNumbers
}

// attributeSentence finds the claims one sentence rests on and the numbers
// it states that no claim does.
func attributeSentence(span span, index []indexed, allNumbers map[string]bool, markers *regexp.Regexp) Sentence {
	s := Sentence{Text: span.text, Start: span.start, End: span.end}
	sTokens := tokens(span.text)
	sNumbers := claims.Numbers(statedText(span.text, markers))
	for n := range sNumbers {
		if !allNumbers[n] {
			s.UngroundedNumbers = append(s.UngroundedNumbers, n)
		}
	}
	sort.Strings(s.UngroundedNumbers)
	hits := rankHits(index, sTokens, sNumbers)
	for _, h := range hits {
		s.Claims = append(s.Claims, h.id)
	}
	if len(hits) > 0 {
		s.Evidence = hits[0].evidence
	}
	return s
}

// rankHits scores every claim against a sentence and keeps the best
// maxClaimsPerSentence: a shared number with a shared word first, then
// enough shared words.
func rankHits(index []indexed, sTokens, sNumbers map[string]bool) []hit {
	var hits []hit
	for _, c := range index {
		shared, numbers := countShared(sTokens, c.tokens), countShared(sNumbers, c.numbers)
		if numbers > 0 && shared > 0 {
			hits = append(hits, hit{c.id, 100*numbers + shared, "number"})
		} else if shared >= minSharedTokens && shared*100 >= minSharedPercent*len(sTokens) {
			hits = append(hits, hit{c.id, shared, "lexical"})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	return hits[:min(len(hits), maxClaimsPerSentence)]
}

// countShared counts the members of a that b also has.
func countShared(a, b map[string]bool) int {
	n := 0
	for k := range a {
		if b[k] {
			n++
		}
	}
	return n
}

// count adds a sentence to the totals.
func (att *Attribution) count(s Sentence) {
	if len(s.Claims) > 0 {
		att.Attributed++
	} else {
		att.Unattributed++
	}
	if len(s.UngroundedNumbers) > 0 {
		att.SentencesWithUngroundedNumbers++
	}
}

const (
	// minSharedTokens and minSharedPercent set the lexical threshold: at
	// least this many content words in common, and at least this share of
	// the sentence's own content words. Below it two sentences on the same
	// topic match by coincidence; above it they are saying the same thing.
	minSharedTokens  = 3
	minSharedPercent = 35
	// maxClaimsPerSentence keeps the map readable. A sentence that really
	// draws on four claims is rare; one that "matches" six is noise.
	maxClaimsPerSentence = 3
)

var (
	wordPat = regexp.MustCompile(`[\p{L}][\p{L}\p{N}'-]{2,}`)
	// leadMarker strips list bullets, blockquote bars and their combinations
	// from the start of a line, keeping the byte count so offsets stay true.
	// A bullet counts only when followed by whitespace, so a line that opens
	// in bold ("**A single number...**") is prose, not a list.
	leadMarker = regexp.MustCompile(`^(?:\s*(?:>|[-*+]\s|\d+[.)]\s))*\s*`)
)

// tokens returns the content words of s: lower-cased, stopwords removed,
// a trailing plural s dropped so "agents" and "agent" agree.
func tokens(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range wordPat.FindAllString(strings.ToLower(s), -1) {
		w = strings.Trim(w, "'-")
		if len(w) < 3 || rules.WriterStopwords[w] {
			continue
		}
		out[strings.TrimSuffix(w, "s")] = true
	}
	return out
}

// Source is one input document and the digest of the bytes that were read.
type Source struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	// URL is where a fetched source came from, or the permanent address a
	// source gives of itself, as an arXiv preprint does.
	URL string `json:"url,omitempty"`
}

// Original is the address of the one document an article was made from, or
// "" when it was made from several or the address is not known.
func Original(sources []Source) string {
	if len(sources) != 1 {
		return ""
	}
	return sources[0].URL
}

// ManifestInput is everything the manifest binds together.
type ManifestInput struct {
	Title   string
	Body    string
	Version string
	Engine  string
	Model   string
	// ExtractedBy names each engine and model the claims came from, as
	// "engine/model", which need not be the one that wrote the article.
	ExtractedBy []string
	// NoModel says no trained model read, chose or wrote any of it.
	NoModel       bool
	Reader        string
	ReaderModel   string // the vision model a reader sent pages to, if any
	PromptVersion string
	LedgerSHA256  string
	Ledger        string // the ledger's file name; see Grounding.Ledger
	Sources       []Source
	// CorrectionLog binds the required local audit log of a fact-check edit.
	CorrectionLog *Source
	When          time.Time
	Attribution   *Attribution
	// LimitationsGiven and LimitationsCarried are how many limitation
	// claims the writer was given and how many the article carries (see
	// validate.LimitationRetention).
	LimitationsGiven   int
	LimitationsCarried int
	// References are the works the article cites, as resolved.
	References []CitedReference
	// Derivations are the numbers the article computes from data values,
	// each recomputed before it was accepted.
	Derivations []data.Derivation
	// Renditions are the other formats written from the article.
	Renditions []Rendition
	// Offline records a run made under --offline, with the network cut
	// off (ADR 0023).
	Offline bool
	// Refinement records gated critique-and-edit rounds when --refine > 0
	// (plan item P2.7). Omitted when empty so ordinary manifests are unchanged.
	Refinement []RefineRound
}

// RefineLabel is the C2PA assertion label recording gated refinement rounds.
const RefineLabel = "com.draftlib.refine"

// RefineRound records one gated refinement iteration in the manifest.
type RefineRound struct {
	Round    int      `json:"round"`
	Issues   []string `json:"issues,omitempty"`
	Proposed int      `json:"proposed"`
	Applied  int      `json:"applied"`
	Accepted bool     `json:"accepted"`
	Reason   string   `json:"reason,omitempty"`
	// Engine and Model proposed the round's edits, which need not be the
	// ones that wrote the article.
	Engine string `json:"engine,omitempty"`
	Model  string `json:"model,omitempty"`
}

// Manifest is a C2PA manifest definition in the shape c2patool reads: the
// generator, a created action naming the software agent, and a grounding
// assertion under draft's own label. It is a definition, not a signed
// manifest: draft holds no signing key, and embedding a manifest is the
// publisher's step (c2patool -m <this file>). Everything a signer needs to
// bind the article to its evidence is here.
type Manifest struct {
	ClaimGeneratorInfo []Generator  `json:"claim_generator_info"`
	Title              string       `json:"title"`
	Format             string       `json:"format"`
	Assertions         []Assertion  `json:"assertions"`
	Ingredients        []Ingredient `json:"ingredients,omitempty"`
}

// Generator names the software that produced the manifest.
type Generator struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// Assertion is one labelled statement in the manifest.
type Assertion struct {
	Label string `json:"label"`
	Data  any    `json:"data"`
}

// Ingredient is one input to the article.
type Ingredient struct {
	Title        string `json:"title"`
	Relationship string `json:"relationship"`
	Format       string `json:"format,omitempty"`
	// DocumentID names a cited work's DOI or arXiv link, or a fetched source's URL.
	DocumentID string `json:"document_id,omitempty"`
}

// GroundingLabel is the assertion label draft's own evidence sits under.
const GroundingLabel = "com.draftlib.grounding"

// Grounding is the data of the com.draftlib.grounding assertion.
type Grounding struct {
	Schema        int    `json:"schema"`
	ArticleSHA256 string `json:"article_sha256"`
	LedgerSHA256  string `json:"ledger_sha256,omitempty"`
	// Ledger is the file name of the ledger LedgerSHA256 is the digest of,
	// so --verify compares only that file and never one another attempt
	// on the same sources left behind. Omitted by runs before it existed.
	Ledger        string `json:"ledger,omitempty"`
	PromptVersion string `json:"prompt_version,omitempty"`
	Engine        string `json:"engine,omitempty"`
	Model         string `json:"model,omitempty"`
	// ExtractedBy is the engine and model behind the claims, as
	// "engine/model"; omitted when they came from a resumed ledger.
	ExtractedBy                    []string `json:"extracted_by,omitempty"`
	Reader                         string   `json:"reader,omitempty"`
	ReaderModel                    string   `json:"reader_model,omitempty"`
	Sources                        []Source `json:"sources,omitempty"`
	Claims                         []string `json:"claims,omitempty"`
	Sentences                      int      `json:"sentences"`
	Attributed                     int      `json:"attributed"`
	Unattributed                   int      `json:"unattributed"`
	SentencesWithUngroundedNumbers int      `json:"sentences_with_ungrounded_numbers"`
	// LimitationsGiven and LimitationsCarried record how many of the
	// source's stated limitations the writer was given and the article
	// carries. Omitted when none were given, so older manifests read alike.
	LimitationsGiven   int `json:"limitations_given,omitempty"`
	LimitationsCarried int `json:"limitations_carried,omitempty"`
	// References are the works the article cites and what resolved each,
	// with the digest of the record relied on. Omitted when it cites none.
	References []CitedReference `json:"references,omitempty"`
	// Derivations are the article's computed numbers, with the values
	// each was computed from, so a reader can redo the arithmetic.
	Derivations []data.Derivation `json:"derivations,omitempty"`
	// Signed records that a signed credential was issued for this manifest,
	// so a credential deleted later reads as missing, not as a set that was
	// never signed. Set by MarkSigned; omitted when false, so an unsigned
	// manifest is unchanged.
	Signed bool `json:"signed,omitempty"`
	// Renditions are the other formats the article was written in, each
	// with its digest. Omitted when none was asked for.
	Renditions []Rendition `json:"renditions,omitempty"`
	// Offline records that the run had the network cut off: Ollama on
	// loopback only and every helper sandboxed (ADR 0023). Omitted when
	// false, so an ordinary run's manifest is unchanged.
	Offline bool `json:"offline,omitempty"`
	// CorrectionLog is required evidence when present, even when source files
	// have not travelled with the article. Its path is a local file name.
	CorrectionLog *Source `json:"correction_log,omitempty"`
}

// digitalSourceType is the IPTC term for content produced by a trained
// algorithm; it is what the C2PA actions assertion expects for model output.
const digitalSourceType = "http://cv.iptc.org/newscodes/digitalsourcetype/trainedAlgorithmicMedia"

// ruleSourceType is the IPTC term for content an algorithm made that was not
// trained on anything: sentences of the source that draft's rules chose.
const ruleSourceType = "http://cv.iptc.org/newscodes/digitalsourcetype/algorithmicMedia"

// NewManifest builds the manifest definition for one article.
func NewManifest(in ManifestInput) Manifest {
	sum := sha256.Sum256([]byte(in.Body))
	when := in.When
	if when.IsZero() {
		when = time.Now()
	}
	g := Grounding{
		Schema:             Schema,
		ArticleSHA256:      hex.EncodeToString(sum[:]),
		LedgerSHA256:       in.LedgerSHA256,
		Ledger:             in.Ledger,
		PromptVersion:      in.PromptVersion,
		Engine:             in.Engine,
		Model:              in.Model,
		ExtractedBy:        in.ExtractedBy,
		Reader:             in.Reader,
		ReaderModel:        in.ReaderModel,
		Sources:            in.Sources,
		LimitationsGiven:   in.LimitationsGiven,
		LimitationsCarried: in.LimitationsCarried,
		References:         in.References,
		Derivations:        in.Derivations,
		Offline:            in.Offline,
		Renditions:         in.Renditions,
		CorrectionLog:      in.CorrectionLog,
	}
	if in.Attribution != nil {
		for _, c := range in.Attribution.Claims {
			g.Claims = append(g.Claims, c.ID)
		}
		g.Sentences = len(in.Attribution.Sentences)
		g.Attributed = in.Attribution.Attributed
		g.Unattributed = in.Attribution.Unattributed
		g.SentencesWithUngroundedNumbers = in.Attribution.SentencesWithUngroundedNumbers
	}
	m := Manifest{
		ClaimGeneratorInfo: []Generator{{Name: "draft", Version: in.Version}},
		Title:              in.Title,
		Format:             "text/markdown",
		Assertions:         manifestAssertions(in, g, when),
	}
	for _, s := range in.Sources {
		m.Ingredients = append(m.Ingredients, Ingredient{Title: baseName(s.Path), Relationship: "inputTo", Format: formatOf(s.Path), DocumentID: s.URL})
	}
	m.Ingredients = append(m.Ingredients, referenceIngredients(in.References)...)
	return m
}

func manifestAssertions(in ManifestInput, g Grounding, when time.Time) []Assertion {
	source, disclosure := digitalSourceType, []Assertion{{Label: AIDisclosureLabel, Data: newAIDisclosure(in.Model)}}
	if in.NoModel {
		source, disclosure = ruleSourceType, nil
	}
	out := append([]Assertion{
		{Label: "c2pa.actions", Data: map[string]any{"actions": []map[string]any{{
			"action":            "c2pa.created",
			"digitalSourceType": source,
			"softwareAgent":     map[string]string{"name": "draft", "version": in.Version},
			"when":              when.UTC().Format(time.RFC3339),
		}}}},
	}, append(disclosure, Assertion{Label: GroundingLabel, Data: g})...)
	if len(in.Refinement) > 0 {
		out = append(out, Assertion{Label: RefineLabel, Data: map[string]any{"rounds": in.Refinement}})
	}
	return out
}
