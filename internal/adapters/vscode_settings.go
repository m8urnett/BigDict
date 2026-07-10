package adapters

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/m8urnett/BigDict/internal/jsonc"
)

const (
	vscodeKey = "cSpell.userWords"
	ltexKey   = "ltex.dictionary"
)

type settingsArraySpan struct {
	start    int
	end      int
	retained []string
}

type vscodeMetadata struct {
	original string
	spans    []settingsArraySpan
}

// VSCodeSettingsJsonAdapter performs targeted updates of cSpell.userWords
// and every language array in ltex.dictionary. External LTeX file references
// are preserved and discovered separately as plain-word-list targets.
type VSCodeSettingsJsonAdapter struct{}

func (VSCodeSettingsJsonAdapter) Read(path string) (ReadResult, error) {
	raw, err := readFile(path)
	if err != nil {
		return ReadResult{}, err
	}
	var parsed struct {
		LTeXDictionary map[string][]string `json:"ltex.dictionary"`
	}
	if err := jsonc.Unmarshal(raw, &parsed); err != nil {
		return ReadResult{}, fmt.Errorf("%w: %v", ErrUnrecognizedFormat, err)
	}
	text := string(raw)
	var spans []settingsArraySpan
	var words []WordEntry

	if start, end, elems, ok := findJSONStringArray(text, vscodeKey); ok {
		spans = append(spans, settingsArraySpan{start: start, end: end})
		for _, word := range elems {
			words = append(words, WordEntry{Text: word, SourcePath: path})
		}
	}

	if len(parsed.LTeXDictionary) > 0 {
		cleaned := string(jsonc.Clean(raw))
		objStart, objEnd, ok := findJSONContainer(cleaned, ltexKey, '{', '}')
		if !ok {
			return ReadResult{}, fmt.Errorf("%w: %s", ErrUnrecognizedFormat, ltexKey)
		}
		objectText := text[objStart:objEnd]
		languages := make([]string, 0, len(parsed.LTeXDictionary))
		for language := range parsed.LTeXDictionary {
			languages = append(languages, language)
		}
		sort.Strings(languages)
		for _, language := range languages {
			start, end, elems, found := findJSONStringArray(objectText, language)
			if !found {
				return ReadResult{}, fmt.Errorf("%w: %s.%s", ErrUnrecognizedFormat, ltexKey, language)
			}
			span := settingsArraySpan{start: objStart + start, end: objStart + end}
			for _, word := range elems {
				if strings.HasPrefix(word, ":") {
					span.retained = append(span.retained, word)
					continue
				}
				words = append(words, WordEntry{Text: word, SourcePath: path})
			}
			spans = append(spans, span)
		}
	}

	if len(spans) == 0 {
		return ReadResult{}, fmt.Errorf("%w: %s/%s", ErrFieldNotFound, vscodeKey, ltexKey)
	}
	return ReadResult{
		Words:    words,
		Metadata: vscodeMetadata{original: text, spans: spans},
	}, nil
}

func (VSCodeSettingsJsonAdapter) Write(path string, words []string, metadata any) error {
	meta, ok := metadata.(vscodeMetadata)
	if !ok || meta.original == "" || len(meta.spans) == 0 {
		return ErrUnrecognizedFormat
	}
	sort.Slice(meta.spans, func(i, j int) bool { return meta.spans[i].start > meta.spans[j].start })
	text := meta.original
	for _, span := range meta.spans {
		values := append(append([]string{}, words...), span.retained...)
		indent := indentBefore(text, span.start)
		replacement := renderJSONStringArray(values, indent)
		text = text[:span.start] + replacement + text[span.end:]
	}
	return os.WriteFile(path, []byte(text), 0o644)
}
