package adapters

import (
	"fmt"
	"os"
)

const sublimeAddedWordsKey = "added_words"

type sublimeMetadata struct {
	original   string
	arrayStart int
	arrayEnd   int
}

// SublimeSettingsJsonAdapter updates only Sublime Text's added_words array.
// ignored_words is deliberately preserved because it has different semantics.
type SublimeSettingsJsonAdapter struct{}

func (SublimeSettingsJsonAdapter) Read(path string) (ReadResult, error) {
	raw, err := readFile(path)
	if err != nil {
		return ReadResult{}, err
	}
	text := string(raw)
	start, end, elems, ok := findJSONStringArray(text, sublimeAddedWordsKey)
	if !ok {
		return ReadResult{}, fmt.Errorf("%w: %s", ErrFieldNotFound, sublimeAddedWordsKey)
	}

	words := make([]WordEntry, 0, len(elems))
	for _, word := range elems {
		words = append(words, WordEntry{Text: word, SourcePath: path})
	}
	return ReadResult{
		Words:    words,
		Metadata: sublimeMetadata{original: text, arrayStart: start, arrayEnd: end},
	}, nil
}

func (SublimeSettingsJsonAdapter) Write(path string, words []string, metadata any) error {
	meta, ok := metadata.(sublimeMetadata)
	if !ok || meta.original == "" {
		return ErrUnrecognizedFormat
	}
	indent := indentBefore(meta.original, meta.arrayStart)
	replacement := renderJSONStringArray(words, indent)
	text := meta.original[:meta.arrayStart] + replacement + meta.original[meta.arrayEnd:]
	return os.WriteFile(path, []byte(text), 0o644)
}
