// Package jsonc provides conservative JSON-with-comments cleanup for config
// files that otherwise use ordinary JSON data structures.
package jsonc

import (
	"encoding/json"
)

// Unmarshal accepts // and /* */ comments plus trailing commas while
// preserving string contents exactly.
func Unmarshal(data []byte, value any) error {
	return json.Unmarshal(Clean(data), value)
}

// Clean replaces comments and trailing commas with spaces so byte offsets and
// line structure remain stable for callers that also perform targeted edits.
func Clean(data []byte) []byte {
	out := append([]byte(nil), data...)
	inString := false
	escaped := false
	lineComment := false
	blockComment := false

	for i := 0; i < len(out); i++ {
		c := out[i]
		if lineComment {
			if c == '\n' || c == '\r' {
				lineComment = false
			} else {
				out[i] = ' '
			}
			continue
		}
		if blockComment {
			if c == '*' && i+1 < len(out) && out[i+1] == '/' {
				out[i], out[i+1] = ' ', ' '
				i++
				blockComment = false
			} else if c != '\n' && c != '\r' {
				out[i] = ' '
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
		if c == '/' && i+1 < len(out) {
			switch out[i+1] {
			case '/':
				out[i], out[i+1] = ' ', ' '
				i++
				lineComment = true
				continue
			case '*':
				out[i], out[i+1] = ' ', ' '
				i++
				blockComment = true
				continue
			}
		}
	}

	inString = false
	escaped = false
	for i := 0; i < len(out); i++ {
		c := out[i]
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
		if c != ',' {
			continue
		}
		j := i + 1
		for j < len(out) && (out[j] == ' ' || out[j] == '\t' || out[j] == '\r' || out[j] == '\n') {
			j++
		}
		if j < len(out) && (out[j] == ']' || out[j] == '}') {
			out[i] = ' '
		}
	}
	return out
}
