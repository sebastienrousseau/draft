// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"os"
	"strconv"
	"strings"
)

// envBool reads a boolean environment variable in the forms users actually
// write. It is deliberately narrow: anything else is false rather than an
// error, because a mistyped opt-in flag should not stop a run.
func envBool(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// envBoolDefault is envBool for a switch whose default depends on the run:
// unset or unrecognised keeps def, and only an explicit word changes it.
func envBoolDefault(name string, def bool) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	}
	return def
}

func env(name, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(name)); v != "" {
		return v
	}
	return fallback
}

// envInt reads a numeric environment variable, clamped at both ends. A value
// outside [minValue, maxValue] falls back to the default and is reported: a
// silently ignored tunable is worse than a rejected one, because the user
// believes it took effect.
func envInt(warn func(string, ...any), name string, fallback, minValue, maxValue int) int {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		warn("%s=%q is not a number; using %d", name, raw, fallback)
		return fallback
	}
	if v < minValue || v > maxValue {
		warn("%s=%d is outside [%d, %d]; using %d", name, v, minValue, maxValue, fallback)
		return fallback
	}
	return v
}

// flagInt applies a numeric flag over the value already resolved from the
// environment or default, under the same bounds envInt enforces: a flag is
// no more trustworthy than a variable, and an unclamped --num-ctx could ask
// Ollama for an allocation the machine cannot make. Zero means the flag was
// not passed, because that is the zero value the flag package leaves.
func flagInt(warn func(string, ...any), name string, v, current, minValue, maxValue int) int {
	if v == 0 {
		return current
	}
	if v < minValue || v > maxValue {
		warn("%s=%d is outside [%d, %d]; using %d", name, v, minValue, maxValue, current)
		return current
	}
	return v
}
