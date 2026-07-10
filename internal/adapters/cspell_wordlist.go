package adapters

import (
	"os"
	"strings"
)

type cspellWordListMetadata struct {
	encoding detected
	newline  string
	lines    []string
	insertAt int
}

// CSpellWordListAdapter handles files referenced by dictionaryDefinitions
// entries with addWords: true. It merges plain word entries while preserving
// comments and CSpell's special !, +, *, and ~ directive entries verbatim.
type CSpellWordListAdapter struct{}

func (CSpellWordListAdapter) Read(path string) (ReadResult, error) {
	raw, err := readFile(path)
	if err != nil {
		return ReadResult{}, err
	}
	enc := detectEncoding(raw)
	text, err := decodeText(raw, enc)
	if err != nil {
		return ReadResult{}, err
	}
	newline := "\n"
	if strings.Contains(text, "\r\n") {
		newline = "\r\n"
	}

	lines := splitLines(text)
	insertAt := len(lines)
	var words []WordEntry
	for i, line := range lines {
		entry := strings.TrimSpace(line)
		if entry == "" || strings.HasPrefix(entry, "#") || isCSpellDirective(entry) {
			continue
		}
		if insertAt == len(lines) {
			insertAt = i
		}
		words = append(words, WordEntry{Text: entry, SourcePath: path})
	}

	return ReadResult{
		Words: words,
		Metadata: cspellWordListMetadata{
			encoding: enc,
			newline:  newline,
			lines:    lines,
			insertAt: insertAt,
		},
	}, nil
}

func (CSpellWordListAdapter) Write(path string, words []string, metadata any) error {
	meta, ok := metadata.(cspellWordListMetadata)
	if !ok {
		return ErrUnrecognizedFormat
	}
	if meta.newline == "" {
		meta.newline = "\n"
	}

	var preserved []string
	insertAt := meta.insertAt
	plainBeforeInsert := 0
	for i, line := range meta.lines {
		entry := strings.TrimSpace(line)
		if entry != "" && !strings.HasPrefix(entry, "#") && !isCSpellDirective(entry) {
			if i < insertAt {
				plainBeforeInsert++
			}
			continue
		}
		preserved = append(preserved, line)
	}
	insertAt -= plainBeforeInsert
	if insertAt < 0 || insertAt > len(preserved) {
		insertAt = len(preserved)
	}

	outLines := make([]string, 0, len(preserved)+len(words))
	outLines = append(outLines, preserved[:insertAt]...)
	outLines = append(outLines, words...)
	outLines = append(outLines, preserved[insertAt:]...)
	for len(outLines) > 0 && outLines[len(outLines)-1] == "" {
		outLines = outLines[:len(outLines)-1]
	}
	body := strings.Join(outLines, meta.newline)
	if len(outLines) > 0 {
		body += meta.newline
	}
	out, err := encodeText(body, meta.encoding)
	if err != nil {
		return err
	}
	return os.WriteFile(path, out, 0o644)
}

func isCSpellDirective(entry string) bool {
	return strings.ContainsAny(entry, "!+*~")
}
