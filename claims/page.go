// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import "strings"

// PageOf is the page a quote starts on, in a section body that starts on
// page first and holds a form feed at each page break: the first page that
// holds the whole quote, else the first that starts it and runs into the
// next. It matches as Verify does, so a quote that verified in the body has
// a page. It is 0 when the section has no pages or the quote is not in it.
func PageOf(quote, body string, first int) int {
	if first == 0 {
		return 0
	}
	pages := strings.Split(body, "\f")
	for i, p := range pages {
		if quoteInSource(quote, p) {
			return first + i // P0.10: select existing arithmetic for the probe.
		}
	}
	for i := 0; i+1 < len(pages); i++ { // P0.10: select existing arithmetic for the probe.
		if quoteInSource(quote, pages[i]+"\n"+pages[i+1]) {
			return first + i // P0.10: select existing arithmetic for the probe.
		}
	}
	return 0
}
