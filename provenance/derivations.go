// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"fmt"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/data"
)

// checkDerivations recomputes every derivation the manifest records, so an
// edited result fails verification as an edited article does. When the
// kept ledger matched its digest, each value is also checked against the
// data claim its ID names: the arithmetic must hold on the numbers the
// source gave, not on numbers written into the manifest afterwards.
func (r *CheckReport) checkDerivations(ds []data.Derivation, ledger []byte) {
	r.Derivations = len(ds)
	var values map[string]string
	if r.LedgerChecked && r.LedgerMatches && len(ds) > 0 {
		if v, err := claims.LedgerValues(ledger); err == nil {
			values, r.DerivationValuesChecked = v, true
		}
	}
	for _, d := range ds {
		if err := data.Check(d); err != nil {
			r.DerivationProblems = append(r.DerivationProblems, err.Error())
		}
		if values == nil {
			continue
		}
		r.DerivationProblems = append(r.DerivationProblems, valueProblems(d, values)...)
	}
}

// valueProblems says where a derivation's values differ from the ledger.
func valueProblems(d data.Derivation, values map[string]string) []string {
	var out []string
	for _, side := range [][2]string{{d.A, d.AValue}, {d.B, d.BValue}} {
		got, ok := values[side[0]]
		switch {
		case !ok:
			out = append(out, fmt.Sprintf("%s %s %s: the ledger has no value %s", d.Op, d.A, d.B, side[0]))
		case got != side[1]:
			out = append(out, fmt.Sprintf("%s %s %s: the ledger gives %s as %s, not %s", d.Op, d.A, d.B, side[0], got, side[1]))
		}
	}
	return out
}
