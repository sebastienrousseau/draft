// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"encoding/json"
	"fmt"
	"strings"
)

func adaptSupport(s Source, data []byte) ([]Case, error) {
	rows, err := decodeLines(data)
	if err != nil {
		return nil, err
	}
	var out []Case
	for i, raw := range rows {
		encoded, _ := json.Marshal(raw)
		var row struct {
			Statement string `json:"statement"`
			Quote     string `json:"quote"`
			Label     *int   `json:"label"`
		}
		if err := json.Unmarshal(encoded, &row); err != nil {
			return nil, err
		}
		if row.Label == nil || (*row.Label != 0 && *row.Label != 1) || strings.TrimSpace(row.Statement) == "" || strings.TrimSpace(row.Quote) == "" {
			return nil, fmt.Errorf("support row lacks valid claim, context or binary gold")
		}
		gold := "attributable"
		if *row.Label == 0 {
			gold = "unsupported"
		}
		c := externalCase(s, fmt.Sprintf("%04d", i), ContextSupport, gold, "")
		c.Reference = ""
		c.ReferenceSHA256 = ""
		c.Support = gold
		c.Manuscript = fmt.Sprintf("%s#jsonl=/%d/statement", s.Data.URL, i)
		c.ManuscriptSHA256 = s.Data.SHA256
		c.Evidence = fmt.Sprintf("%s#jsonl=/%d/quote", s.Data.URL, i)
		c.EvidenceSHA256 = s.Data.SHA256
		out = append(out, c)
	}
	return out, nil
}
