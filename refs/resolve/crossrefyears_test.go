// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"slices"
	"testing"
)

// Crossref dates a work online, in print and by its issue, and registers it: a
// registration before the issue is when the article was first online.
func TestTheYearsCrossrefGives(t *testing.T) {
	date := func(y string) string { return `{"date-parts":[[` + y + `]]}` }
	for _, c := range []struct {
		body string
		want []int
	}{
		{`{"issued":` + date("2020") + `,"published-print":` + date("2021") + `,"published-online":` + date("2019") + `,"created":` + date("2018") + `}`, []int{2020, 2021, 2019, 2018}},
		{`{"issued":` + date("1999") + `,"created":` + date("2005") + `}`, []int{1999}},
		{`{"issued":` + date("2020") + `,"created":` + date("2020") + `}`, []int{2020}},
		{`{"issued":` + date("") + `,"created":` + date("2005") + `}`, nil},
		{`{"journal-issue":{"published-print":` + date("2011") + `,"published-online":` + date("2010") + `}}`, []int{2011, 2010}},
	} {
		works, err := crossrefWork([]byte(`{"message":` + c.body + `}`))
		if err != nil || !slices.Equal(works[0].Years, c.want) {
			t.Errorf("%s: %+v, %v", c.body, works, err)
		}
	}
	works, err := crossrefWork([]byte(`{"message":{"author":[{"given":"Ana","family":"Alvarez"},{"name":"Tide Group"},{"given":"X"}]}}`))
	if err != nil || !slices.Equal(works[0].Names, []string{"Ana Alvarez", "Tide Group"}) || !slices.Equal(works[0].Authors, []string{"Alvarez", "Tide Group"}) {
		t.Errorf("%+v, %v", works, err)
	}
}
