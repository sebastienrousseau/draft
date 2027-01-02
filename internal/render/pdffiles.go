// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"crypto/md5" // #nosec G501 -- PDF names MD5 for a file's checksum; nothing rests on it
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/provenance"
)

// attachment is a file a PDF carries. Whoever has the PDF can open it, so it
// holds nothing the page does not already give away.
type attachment struct {
	name, kind string
	relation   string // what it is to the PDF: its source, or data about it
	about      string
	data       []byte
}

// carried is the provenance record in a PDF: the article's attribution
// without the words of its sources, which may not be public. A claim is
// named by its identifier, which is made from its quotation, so somebody who
// has the source can check it.
type carried struct {
	Schema        int           `json:"schema"`
	Note          string        `json:"note"`
	ArticleSHA256 string        `json:"article_sha256"`
	Original      string        `json:"original,omitempty"`
	Sentences     []carriedSpan `json:"sentences"`
	Attributed    int           `json:"attributed"`
	Unattributed  int           `json:"unattributed"`
}

type carriedSpan struct {
	Index    int      `json:"index"`
	Start    int      `json:"start"`
	End      int      `json:"end"`
	Claims   []string `json:"claims,omitempty"`
	Evidence string   `json:"evidence,omitempty"`
	Unfound  []string `json:"ungrounded_numbers,omitempty"`
}

const carriedNote = "Which sentences of article.md rest on a claim whose quotation is in its source, word for word. " +
	"start and end are byte offsets into article.md. A claim is named by c and the first ten hex digits of the SHA-256 of its normalised quotation; the quotations are left out."

// attachments are the files a PDF of body carries: the article as it was
// written, and what its sentences rest on.
func attachments(body, original string, att provenance.Attribution) []attachment {
	c := carried{Schema: 1, Note: carriedNote, ArticleSHA256: att.ArticleSHA256, Original: original,
		Sentences: []carriedSpan{}, Attributed: att.Attributed, Unattributed: att.Unattributed}
	for _, s := range att.Sentences {
		c.Sentences = append(c.Sentences, carriedSpan{s.Index, s.Start, s.End, s.Claims, s.Evidence, s.UngroundedNumbers})
	}
	record, _ := json.MarshalIndent(c, "", "  ") // strings and numbers, which always marshal
	return []attachment{
		{"article.md", "text/markdown", "Source", "The article this PDF was made from, in Markdown", []byte(body)},
		{"provenance.json", "application/json", "Data", "Which sentences rest on a verified claim, without the sources' words", append(record, '\n')},
	}
}

// attach writes files, and returns the entry that lists them by name and the
// references that tie them to the document.
func (f *pdfFile) attach(files []attachment, modified time.Time) (names, refs string) {
	var list, all strings.Builder
	for _, a := range files {
		when := ""
		if !modified.IsZero() {
			when = " /ModDate (" + modified.UTC().Format("D:20060102150405Z") + ")"
		}
		data := f.packed(fmt.Sprintf(" /Type /EmbeddedFile /Subtype /%s /Params << /Size %d /CheckSum <%X>%s >>",
			strings.ReplaceAll(a.kind, "/", "#2F"), len(a.data), md5.Sum(a.data), when), string(a.data)) // #nosec G401 -- see the import
		id := f.add(fmt.Sprintf("<< /Type /Filespec /F %s /UF %s /Desc %s /AFRelationship /%s /EF << /F %d 0 R /UF %d 0 R >> >>",
			literal(a.name), textString(a.name), textString(a.about), a.relation, data, data))
		fmt.Fprintf(&list, " %s %d 0 R", literal(a.name), id)
		fmt.Fprintf(&all, " %d 0 R", id)
	}
	return " /EmbeddedFiles << /Names [" + list.String() + " ] >>", all.String()
}
