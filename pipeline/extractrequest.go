// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/picks"
	"github.com/sebastienrousseau/draft/prompt"
)

// extractRequest builds the extraction request for one section as e should
// receive it. With structured set (DRAFT_STRUCTURED_OUTPUT), an engine that
// enforces Request.Schema gets the claim schema and the prompt that asks for
// it. Every other request gets the text prompt.
//
// Structured output is the offline default and opt-in online
// (config.StructuredOutput). On six paper sections gemma3:4b answered [] for
// one the text prompt found six claims in, but on two full papers qwen3.5:4b
// kept 131 verified claims against 72 and 306 against 218 with it. Online
// engines were not measured. The check comes first so a run without it never
// sends the schema probe at all.
//
// Either way claims.Parse reads the answer and verifies every quote against
// the section, so the format changes and the grounding gate does not.
func extractRequest(body string, e engine.Engine, structured bool) engine.Request {
	req := engine.Request{Kind: engine.KindExtract, Temperature: extractTemperature}
	if structured && e != nil && engine.SupportsSchema(e) {
		req.Prompt = prompt.ClaimJSON(body)
		req.Schema = claims.Schema()
		return req
	}
	req.Prompt = prompt.Claim(body)
	return req
}

// extraction is one section's request and how its answer is read.
type extraction struct {
	engine.Request
	// sentences are what the numbers of an answer stand for; nil when the
	// answer carries the claims themselves.
	sentences []string
}

// newExtraction is the request for one section. An offline run asks which of
// the section's sentences state a finding (config.SentencePicks), where the
// engine can be held to a schema and the section has sentences to number;
// every other request is extractRequest's.
func newExtraction(body string, e engine.Engine, cfg config.Config) extraction {
	// Rules can answer with numbers and with nothing else.
	rules := e != nil && e.Name() == config.EngineRules
	x := extraction{Request: extractRequest(body, e, cfg.StructuredOutput || rules)}
	if !cfg.SentencePicks && !rules || x.Schema == nil {
		return x
	}
	if s := picks.Sentences(body); len(s) > 0 {
		x.sentences = s
		x.Prompt, x.Schema, x.NumPredict, x.Choices = prompt.ClaimNumbers(s), picks.Schema(), picks.AnswerTokens(len(s)), s
	}
	return x
}

// claims is an answer in the form claims.Parse reads, which still verifies
// every quote against the section.
func (x extraction) claims(answer string) string {
	if x.sentences == nil {
		return answer
	}
	return picks.Claims(answer, x.sentences)
}

// version is the prompt version x was built with, for the cache key.
func (x extraction) version() string {
	if x.sentences != nil {
		return prompt.ClaimNumbersVersion()
	}
	if x.Schema != nil {
		return prompt.ClaimJSONVersion()
	}
	return prompt.ClaimVersion()
}
