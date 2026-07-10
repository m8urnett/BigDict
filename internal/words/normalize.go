// Package words implements conservative normalization, dedupe, and
// deterministic sorting of dictionary word lists.
package words

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const maxWordLength = 128

// bomRune is the Unicode byte order mark codepoint (U+FEFF), expressed as
// a numeric escape so no literal BOM byte sequence appears in source.
const bomRune = rune(0xFEFF)

// Normalize trims whitespace, normalizes to Unicode NFC, strips a leading
// BOM, and rejects words that are empty, contain control characters, contain
// path separators, or exceed the maximum length. ok is false when the word
// must be rejected.
func Normalize(raw string) (word string, ok bool) {
	s := strings.TrimPrefix(raw, string(bomRune))
	s = strings.TrimSpace(s)
	if s == "" {
		return "", false
	}

	s = norm.NFC.String(s)

	for _, r := range s {
		if unicode.IsControl(r) {
			return "", false
		}
		if r == '\\' || r == '/' {
			return "", false
		}
	}

	if len([]rune(s)) > maxWordLength {
		return "", false
	}

	return s, true
}
