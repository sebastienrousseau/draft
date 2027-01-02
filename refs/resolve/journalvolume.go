// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/sebastienrousseau/draft/refs"
)

const (
	// volumeRows is how many works are read for their volumes, and minVolumes
	// how many must have one for them to say anything.
	volumeRows = 20
	minVolumes = 5
)

// volumes are the lowest and the highest volume among some works of a journal,
// with the year of each.
type volumes struct {
	low, high         int
	lowYear, highYear int
}

// otherVolume is a volume of the journal that rules out the entry's: a journal's
// volumes only go up, so it can be at no lower one later and no higher one
// before. The entry's own year is asked about first, since most journals
// answer there.
func (c *Crossref) otherVolume(ctx context.Context, j *crossrefJournal, ref refs.Reference) (*Holding, error) {
	// A journal name is read only from an entry with a volume.
	given, _ := strconv.Atoi(volumesIn(afterTitle(ref))[0])
	at := func(volume, year int) *Holding {
		return &Holding{Journal: j.Title, Year: ref.Year, Volume: volume, VolumeYear: year}
	}
	v, err := c.volumesOf(ctx, j, fmt.Sprintf("from-pub-date:%d,until-pub-date:%d", ref.Year, ref.Year), "asc")
	if err != nil {
		return nil, err
	}
	if v != nil {
		return v.beside(given, at), nil
	}
	if v, err = c.volumesOf(ctx, j, fmt.Sprintf("from-pub-date:%d", ref.Year+1), "asc"); err != nil {
		return nil, err
	}
	if v != nil && v.high < given {
		return at(v.high, v.highYear), nil
	}
	if v, err = c.volumesOf(ctx, j, fmt.Sprintf("until-pub-date:%d", ref.Year-1), "desc"); err != nil {
		return nil, err
	}
	if v != nil && v.low > given {
		return at(v.low, v.lowYear), nil
	}
	return nil, nil
}

// beside is what tells a volume from those a journal was at in one year, or nil.
// A journal with several volumes a year has more than were read.
func (v *volumes) beside(given int, at func(volume, year int) *Holding) *Holding {
	slack := v.high - v.low + 1
	if given > v.high+slack {
		return at(v.high, v.highYear)
	}
	if given < v.low-slack {
		return at(v.low, v.lowYear)
	}
	return nil
}

// volumesOf reads the volumes of the journal's works a filter selects, the
// nearest first, or is nil when too few give one.
func (c *Crossref) volumesOf(ctx context.Context, j *crossrefJournal, filter, order string) (*volumes, error) {
	q := url.Values{"filter": {filter}, "sort": {"published"}, "order": {order},
		"rows": {strconv.Itoa(volumeRows)}, "select": {"volume,issued"}}
	var works []Work
	for _, issn := range j.ISSN {
		// Crossref files a journal's works under one of its numbers, and not
		// always the first.
		var err error
		if works, err = c.journalWorks(ctx, issn, q); err != nil {
			return nil, err
		}
		if len(works) > 0 {
			break
		}
	}
	return spanOf(works), nil
}

// spanOf is the volumes works are in, or nil when too few give one.
func spanOf(works []Work) *volumes {
	var out volumes
	counted := 0
	for _, w := range works {
		v, err := strconv.Atoi(w.Volume)
		if err != nil {
			continue
		}
		if counted == 0 || v < out.low {
			out.low, out.lowYear = v, w.Year
		}
		if counted == 0 || v > out.high {
			out.high, out.highYear = v, w.Year
		}
		counted++
	}
	if counted < minVolumes {
		return nil
	}
	return &out
}
