// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import "testing"

// Both faulty lines are from a digest of PMC13912649, 2026-12-30.
func TestARestatementKeepsAnAimAnAim(t *testing.T) {
	const applied = "Model 4 was applied to establish the mediating effect of online altruistic motivation, and Model 7 was applied to test first-stage moderation by self-esteem."
	const indirect = "Specifically, online social support was directly associated with online altruistic behavior, while also exerting an indirect effect through the activation of altruistic motivation."
	const share = "The first factor accounted for 22.435% of the total variance, below the conventional 50% threshold."
	const two = "The survey was used to confirm the scale, and Model 4 was applied to establish mediation."
	for _, c := range []struct{ said, quote, want string }{
		{"Model 4 established online altruistic motivation's mediating effect while Model 7 tested self-esteem moderation.", applied, `turns the aim to "establish" into a result`},
		{"Model 4 served to establish the mediating effect of online altruistic motivation, while Model 7 tested moderation.", applied, ""},
		{"Model 4 found online altruistic motivation mediation while Model 7 tested self-esteem moderation.", applied, `turns the aim to "establish" into a result`},
		{"The first factor accounts for 22.435%, which is below the conventional 50% threshold.", share, "does not say what 22.435% is a share of"},
		{"The first factor accounted for a share below the conventional 50% threshold.", share, ""},
		{"Online support was directly associated with altruistic behavior, and in part through altruistic motivation.", indirect, ""},
		{"Stress lowers sleep quality indirectly, through late meals.", "Stress lowers the quality of sleep through meals that are late.", ""},
		{"A survey served to confirm the scale, and Model 4 established mediation.", two, `turns the aim to "establish" into a result`},
		{"A survey served to confirm the scale, and Model 4 to establish mediation.", two, ""},
		{"The first factor explains 22.435% of variance, below the conventional 50% threshold.", share, ""},
		{"Specifically, online social support directly linked to altruistic behavior while indirectly activating altruistic motivation.", indirect, `calls what "indirect" runs through indirect`},
		{"Online social support was linked to online altruistic behavior directly, and indirectly by activating altruistic motivation.", indirect, ""},
	} {
		if got := RestatementFault(c.said, c.quote); got != c.want {
			t.Errorf("RestatementFault(%q) = %q, want %q", c.said, got, c.want)
		}
	}
}
