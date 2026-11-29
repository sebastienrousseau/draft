// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import "testing"

func TestStopSectionIsAHeadingNotASentence(t *testing.T) {
	for _, line := range []string{
		"References", "REFERENCES", "## References", "7 References", "VII. REFERENCES",
		"Bibliography", "Acknowledgements", "ACKNOWLEDGMENTS", "Acknowledgments. This work was funded by NSF.",
		"Appendix", "Appendix A", "Appendix B: Proofs", "Appendix A Proofs of the Main Theorem", "APPENDICES",
	} {
		if !stopSection.MatchString(line) {
			t.Errorf("%q is a stop heading", line)
		}
	}
	for _, line := range []string{
		"references to detailed inputs, proposed action parameters, policy decision reason codes",
		"Appendix D presents a detailed case study of a confirmed",
		"Appendix A shows the full prompt.",
		"bibliography management is out of scope",
	} {
		if stopSection.MatchString(line) {
			t.Errorf("%q is prose, not a heading", line)
		}
	}
}
