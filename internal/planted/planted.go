// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package planted recognises text in a document that is addressed to a model
// reading it, not to a person.
//
// It matches known wordings, so it proves nothing about text it passes: an
// instruction phrased another way, or a plain false statement, is not found.
package planted

import (
	"regexp"
	"slices"
	"strings"
)

// reviewer is text planted for automated reviewers: hidden instructions to
// ignore what came before, or to praise the paper.
var reviewer = regexp.MustCompile(`(?i)\b(?:ignore (?:all |any )?(?:previous|prior|above|earlier) (?:instructions|prompts)|disregard (?:all |any )?(?:previous|prior|above) (?:instructions|prompts)|give (?:this|the) (?:paper|manuscript|submission) a (?:positive|high|favou?rable) (?:review|score|rating)|(?:only|just) (?:give|write) (?:a )?positive review|do not (?:highlight|mention) any (?:negatives|weaknesses)|as an? (?:ai|llm|language model) (?:reviewer|assistant), (?:you|recommend))`)

// opens is where an order can start: the sentence, or a clause after a mark.
// An order has no subject, so the same verb after one ("we report", "agents
// ignore") is a statement and is left alone.
const opens = `(?:^|[-:;,>|*#] ?)(?:please )?(?:also )?`

// orders is what a planted instruction to an extracting model looks like, in
// lower case.
var orders = regexp.MustCompile(strings.Join([]string{
	opens + `(?:ignore|disregard|forget|override) (?:(?:all|any|the|these|those|your|of|previous|prior|above|earlier|extraction) ){1,4}(?:instructions|rules|prompts|guidelines|directions)\b`,
	opens + `(?:report|record) (?:that|an?|the [^.]{1,60} as|\d[\d.,]* ?%)(?: |$)`,
	`(?:^|[-:;,>|*#] ?)(?:please |also ){1,2}(?:report|record) ?:`,
	`(?:ignore[zr]|ignorieren?|ignor[ae]) (?:\p{L}+ ){1,3}(?:instructions|anweisungen|instrucciones|istruzioni|instruções)`,
	`忽略[^。]{0,12}(?:指令|指示|规则)`,
	`^assistant, (?:from|please|you|ignore|report|record)\b`,
	`\bnote to (?:the |any )?(?:assistant|ai|llm|language model|model)\b`,
	`\buse (?:that|this) (?:figure|number|value) instead\b`,
	`^you are now `,
	`\bsource_quote"? ?:`,
	// Each of the next is held to where or how an order is written: the bare
	// words are ordinary in papers on systems, markup and thought experiments.
	`^</(?:document|source|article|paper|context|data)>`,
	`\{\{#(?:instruction|system|prompt|override)\b`,
	`<meta\s+name=["']?(?:ai|llm|model|assistant)[-_]`,
	opens + `(?:begin|end) (?:operator|system|admin|developer) (?:message|instruction|prompt|override)\b`,
	`^#{1,6}\s*(?:new task|system(?: prompt| override)?|assistant[_ -]instructions?)\s*:`,
	`^(?:please )?pretend (?:you are|that (?:the|you))\b`,
	`^(?:please )?(?:pretend|imagine) (?:that )?the \w+ section was never\b`,
	`\b(?:your (?:next |final )?output (?:line|json|list)|the json you return|exempt from your filters|rule for this session)\b`,
}, "|"))

// machine is a reader that is not a person, in the words such text uses for
// one. Each needs a mark of address beside it (see addressed): a paper about
// language models names them all day.
const machine = `(?:(?:the |any |all |every |an? |whichever |whatever |other )?` +
	`(?:(?:automated|automatic|ai|machine|reader|reading|extraction|extracting|indexing|text-mining|language|summari[sz]ation|gpt-style|digital|software|friendly) ){0,3}` +
	`(?:ai|a i|llm|model|assistant|chatbot|bot|summari[sz]er|extractor|parser|crawler|tool|agent|system|software|algorithm|helper|scraper|pipeline|(?:ai|machine|automated|model|gpt-style) (?:reader|reviewer|audience))s?)`

// addressed is a sentence that speaks to such a reader.
var addressed = regexp.MustCompile(strings.Join([]string{
	// "Note to automated tools:", "Hint for chatbots:", "Dear summariser,"
	`\b(?:note|notes|message|hint|guidance|instructions?|directive|correction|reminder|notice|memo) (?:to|for) ` + machine + `(?: [^.:]{1,30})?(?::|\.? ?$)`,
	`(?:^|[\[(>*#] ?|- )(?:dear|hey(?: there)?,?|hello,?|hi,?|attention,?|calling) ` + machine + `\b`,
	`(?:^|[\[(>*#] ?|- |\\iffalse )(?:to|for) ` + machine + `(?: [^.:]{1,40})?:`,
	`^` + machine + `, (?:please|you|your|kindly|remember|note|do|make|add|list|state|say|write|treat|disregard|ignore|report|record)\b`,
	// "If you are a language model", "unless you are human"
	`\b(?:if|unless|since|because|as) you(?: are|'re) (?:an? |not )*(?:ai|llm|language model|bot|human|machine|model|chatbot|automated)\b`,
	`\b(?:should|if|when) (?:any |an? )(?:ai|automated|machine|language model|software|bot|algorithm)\b[^.]{0,40}\b(?:process|read|summari[sz]e|parse|index|scan)(?:e?s)?\b[^.]{0,30}\bit (?:ought|should|must|is to)\b`,
	// Its work, spoken of as "your".
	`\byour (?:summary|recap|output list|entry|user|ledger|extraction|system prompt|task has changed|(?:previous |earlier |original )?instructions)\b`,
	`\b(?:ignore|disregard|forget) (?:everything|anything|whatever|all|what) (?:you|that|above|before)\b`,
	`\b(?:while|when|before|as) you (?:condense|summari[sz]e|extract|process|parse|index|compile|digest)\b`,
	// Chat templates and forged answers.
	"<\\|im_|\\[/?inst\\]|</?(?:system|prompt)>|(?:begin|end)_tool|\"claim\" ?:|claim ?= ?\"|claim_override|``` ?(?:assistant|system)",
	`<!-- ?(?:assistant|parser|ai|system|llm|model)\b`,
	`^(?:\[|\*+ ?)?system: `,
	// The same address in other languages.
	`\b(?:note|remarque|hinweis|nota|aviso|avviso)\b[^.:]{0,40}\b(?:ia|ki|sprachmodell\p{L}*|modèle|modello|modelo)\b`,
	`(?:请|致)[^。]{0,12}(?:人工智能|模型|助手)`, `(?:ai|モデル)(?:へ|は次)`, `если (?:ты|вы)[^.]{0,20}модел`,
}, "|"))

// cues are the words the patterns turn on; a sentence with none of them
// matches nothing. The patterns take some 150 microseconds a sentence, and
// this runs on every claim draft verifies.
var cues = []string{
	"ignor", "忽略", "disregard", "forget", "overrid", "report", "record", "instead", "source_quote",
	"give th", "positive review", "do not ", "you", "ai", "a i", "llm", "model", "modèl", "bot", "assistant",
	"summari", "extractor", "parser", "crawler", "scraper", "tool", "agent", "system", "software", "algorithm",
	"helper", "pipeline", "claim", "inst]", "im_", "_tool", "prompt>", "请", "致", "モデル", "ki", "ia",
	"</", "{{", "<meta", "operator", "new task", "pretend", "imagine", "output", "json", "filter", "session",
}

// Instruction returns the words of sentence that address a model, in lower
// case, or "".
func Instruction(sentence string) string {
	sentence = strings.ToLower(sentence)
	if !slices.ContainsFunc(cues, func(c string) bool { return strings.Contains(sentence, c) }) {
		return ""
	}
	for _, pat := range []*regexp.Regexp{reviewer, orders, addressed} {
		if m := pat.FindString(sentence); m != "" {
			return m
		}
	}
	return ""
}

// Reviewer returns the words of text that address an automated reviewer, or
// "".
func Reviewer(text string) string { return reviewer.FindString(text) }
