package adapters

import (
	"fmt"
	"os"

	"github.com/m8urnett/BigDict/internal/jsonc"
)

// cspellMetadata records the original file text and the byte span of
// whichever array key (words/userWords) was matched, so Write can replace
// just that span and preserve unrelated fields untouched.
type cspellMetadata struct {
	original   string
	key        string
	arrayStart int
	arrayEnd   int
}

// CSpellJsonAdapter performs a targeted edit of the "words" or "userWords"
// array in cspell.json / .cspell.json, preserving all unrelated fields.
// External addWords dictionaries are discovered as their own targets.
type CSpellJsonAdapter struct{}

func (CSpellJsonAdapter) Read(path string) (ReadResult, error) {
	raw, err := readFile(path)
	if err != nil {
		return ReadResult{}, err
	}
	text := string(raw)

	var probe map[string]any
	if err := jsonc.Unmarshal(raw, &probe); err != nil {
		return ReadResult{}, fmt.Errorf("%w: %v", ErrUnrecognizedFormat, err)
	}

	key := "words"
	start, end, elems, ok := findJSONStringArray(text, key)
	if !ok {
		key = "userWords"
		start, end, elems, ok = findJSONStringArray(text, key)
	}
	if !ok {
		return ReadResult{}, fmt.Errorf("%w: words/userWords", ErrFieldNotFound)
	}

	var words []WordEntry
	for _, w := range elems {
		words = append(words, WordEntry{Text: w, SourcePath: path})
	}

	return ReadResult{
		Words:    words,
		Metadata: cspellMetadata{original: text, key: key, arrayStart: start, arrayEnd: end},
	}, nil
}

func (CSpellJsonAdapter) Write(path string, words []string, metadata any) error {
	meta, ok := metadata.(cspellMetadata)
	if !ok || meta.original == "" {
		return ErrUnrecognizedFormat
	}

	indent := indentBefore(meta.original, meta.arrayStart)
	replacement := renderJSONStringArray(words, indent)

	newText := meta.original[:meta.arrayStart] + replacement + meta.original[meta.arrayEnd:]
	return os.WriteFile(path, []byte(newText), 0o644)
}
