// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import _ "embed"

//go:embed sources.json
var reviewedSources string

// DefaultSources returns the reviewed catalogue, including blocked sources.
// Source text is never embedded; these are permissions, labels and byte pins.
func DefaultSources() string { return reviewedSources }
