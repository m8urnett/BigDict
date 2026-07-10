package words

import (
	"unicode"

	"golang.org/x/text/cases"
)

var foldCaser = cases.Fold(cases.Compact)

// foldKey produces the Unicode case-insensitive dedupe key for a word.
func foldKey(s string) string {
	return foldCaser.String(s)
}

// hasInternalUppercase reports whether s is mixed-case with an uppercase
// letter that is not the first character (e.g. "OAuth", "GitHub"). An
// all-uppercase word like "FOO" does not qualify: it has no lowercase
// letters to distinguish it as an internal-capitalization variant.
func hasInternalUppercase(s string) bool {
	runes := []rune(s)
	hasLower := false
	hasInternalUpper := false
	for i, r := range runes {
		if unicode.IsLower(r) {
			hasLower = true
		}
		if i > 0 && unicode.IsUpper(r) {
			hasInternalUpper = true
		}
	}
	return hasLower && hasInternalUpper
}

// Dedupe collapses words that fold to the same case-insensitive key,
// preserving one spelling per key. Preference order:
//  1. a variant containing internal uppercase
//  2. the first-seen variant
//  3. (unreachable fallback) the fold-normalized spelling
//
// Order of first appearance among distinct keys is preserved in the output.
func Dedupe(input []string) []string {
	chosen := make(map[string]string)
	var order []string

	for _, w := range input {
		key := foldKey(w)
		existing, seen := chosen[key]
		if !seen {
			chosen[key] = w
			order = append(order, key)
			continue
		}

		if hasInternalUppercase(existing) {
			// Keep the existing internal-uppercase variant.
			continue
		}
		if hasInternalUppercase(w) {
			chosen[key] = w
			continue
		}
		// Neither has internal uppercase (or existing already won
		// first-seen) — keep first-seen.
	}

	out := make([]string, 0, len(order))
	for _, key := range order {
		out = append(out, chosen[key])
	}
	return out
}
