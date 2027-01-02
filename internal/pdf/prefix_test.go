// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import "testing"

// The page had "non-clinical", and the digest "nonclinical" (PMC13474744,
// 2027-01-01). "Concern" can only be one word.
func TestAPrefixMayHaveItsHyphen(t *testing.T) {
	text := "Symptoms from nonclinical to severe, of concern."
	got := joinedAt("Symptoms from non-\nclinical to severe, of con-\ncern.", text)
	if got["nonclinical"] != len("non") || len(got) != 1 {
		t.Errorf("joined: %v", got)
	}
}
