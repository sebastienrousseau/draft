// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
)

// DOIHandles is the DOI system's own handle API, which knows every DOI any
// registration agency issued: Crossref, DataCite, mEDRA and the rest.
const DOIHandles = "https://doi.org/api/handles/"

// DOIExists asks the DOI system whether doi was ever registered. A DOI
// Crossref has no record of may still be a DataCite one, so a lookup's "not
// found" is not proof it was made up; this is. base is the API's root; ""
// means the public one.
func (f *Fetcher) DOIExists(ctx context.Context, base, doi string) (bool, error) {
	if base == "" {
		base = DOIHandles
	}
	body, err := f.Get(ctx, base+url.PathEscape(doi))
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var r struct {
		ResponseCode int `json:"responseCode"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return false, err
	}
	// 1 is "found"; 100 is "handle not found", 200 "no values".
	return r.ResponseCode == 1, nil
}
