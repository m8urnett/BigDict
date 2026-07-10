package adapters

import (
	"fmt"
	"strings"

	"github.com/m8urnett/BigDict/internal/jsonc"
)

// findJSONStringArray locates the bracketed span `[...]` of a top-level
// JSON(C) array assigned to the given quoted key, e.g. `"cSpell.userWords"`
// or `"words"`. It performs a brace/bracket-depth scan rather than a full
// parse, so it tolerates comments and trailing commas elsewhere in the
// file without reformatting anything outside the matched array.
//
// Returns the start/end byte offsets of the array literal (inclusive of
// the brackets) and the decoded string elements found inside it. ok is
// false if the key isn't found or its value isn't an array of strings.
func findJSONStringArray(text, key string) (start, end int, elems []string, ok bool) {
	cleaned := string(jsonc.Clean([]byte(text)))
	start, end, ok = findJSONContainer(cleaned, key, '[', ']')
	if !ok {
		return 0, 0, nil, false
	}
	if err := jsonc.Unmarshal([]byte(text[start:end]), &elems); err != nil {
		return 0, 0, nil, false
	}
	return start, end, elems, true
}

// renderJSONStringArray renders a JSON array literal of strings, one per
// line, matching common formatter style (2-space indent).
func renderJSONStringArray(words []string, indent string) string {
	if len(words) == 0 {
		return "[]"
	}
	var b strings.Builder
	b.WriteString("[\n")
	for i, w := range words {
		b.WriteString(indent + "  ")
		b.WriteString(escapeJSONString(w))
		if i < len(words)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString(indent + "]")
	return b.String()
}

func escapeJSONString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// indentBefore returns the whitespace run immediately preceding offset on
// its line, used to match the surrounding indentation when re-rendering an
// array literal in place.
func indentBefore(text string, offset int) string {
	lineStart := strings.LastIndexByte(text[:offset], '\n') + 1
	return text[lineStart:offset]
}

// findJSONContainer locates the byte span of an object or array assigned to
// key. It skips strings and JSONC comments while balancing nested containers.
func findJSONContainer(text, key string, open, close byte) (start, end int, ok bool) {
	needle := `"` + key + `"`
	idx := strings.Index(text, needle)
	if idx < 0 {
		return 0, 0, false
	}
	rest := text[idx+len(needle):]
	colon := strings.IndexByte(rest, ':')
	if colon < 0 {
		return 0, 0, false
	}
	offset := idx + len(needle) + colon + 1
	i := 0
	for i < len(text)-offset && strings.ContainsRune(" \t\r\n", rune(text[offset+i])) {
		i++
	}
	if offset+i >= len(text) || text[offset+i] != open {
		return 0, 0, false
	}

	start = offset + i
	depth := 0
	inString := false
	escaped := false
	lineComment := false
	blockComment := false
	for j := start; j < len(text); j++ {
		c := text[j]
		if lineComment {
			if c == '\n' || c == '\r' {
				lineComment = false
			}
			continue
		}
		if blockComment {
			if c == '*' && j+1 < len(text) && text[j+1] == '/' {
				j++
				blockComment = false
			}
			continue
		}
		if inString {
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			continue
		}
		if c == '/' && j+1 < len(text) {
			if text[j+1] == '/' {
				j++
				lineComment = true
				continue
			}
			if text[j+1] == '*' {
				j++
				blockComment = true
				continue
			}
		}
		switch c {
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				return start, j + 1, true
			}
		}
	}
	return 0, 0, false
}
