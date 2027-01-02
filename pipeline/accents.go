// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import "strings"

// accented is the small letters that names in Latin script have with an
// accent, each run after its plain letter. The standard library cannot take an
// accent off, and a page can hold it apart from the letter.
var accented = map[string]string{
	"a": "àáâãäåăą", "c": "çćč", "d": "ď", "e": "èéêëėęě", "g": "ğ", "i": "ìíîï",
	"l": "ĺ", "n": "ñńň", "o": "òóôõöő", "r": "ŕř", "s": "śşš", "t": "ťţ",
	"u": "ùúûüůű", "y": "ýÿ", "z": "źżž",
}

// withoutAccents writes each of those as its plain letter.
var withoutAccents = func() *strings.Replacer {
	var pairs []string
	for plain, letters := range accented {
		for _, c := range letters {
			pairs = append(pairs, string(c), plain)
		}
	}
	return strings.NewReplacer(pairs...)
}()
