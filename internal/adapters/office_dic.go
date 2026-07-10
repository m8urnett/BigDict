package adapters

import (
	"os"
	"strings"
)

// officeMetadata preserves the #LID header line(s) and encoding/newline
// style of a Microsoft Office custom dictionary.
type officeMetadata struct {
	encoding detected
	newline  string
	header   []string // #LID lines, in original order, written verbatim
}

// OfficeDicAdapter handles Microsoft Office custom dictionaries
// (CUSTOM.DIC, RoamingCustom.dic, Custom Dictionary.dic, *custom.dic).
type OfficeDicAdapter struct{}

func (OfficeDicAdapter) Read(path string) (ReadResult, error) {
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

	var header []string
	var words []WordEntry
	for _, line := range splitLines(text) {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#LID") {
			header = append(header, trimmed)
			continue
		}
		words = append(words, WordEntry{Text: trimmed, SourcePath: path})
	}

	return ReadResult{
		Words:    words,
		Metadata: officeMetadata{encoding: enc, newline: newline, header: header},
	}, nil
}

func (OfficeDicAdapter) Write(path string, words []string, metadata any) error {
	meta, _ := metadata.(officeMetadata)
	if meta.newline == "" {
		meta.newline = "\n"
	}

	var lines []string
	lines = append(lines, meta.header...)
	lines = append(lines, words...)

	body := strings.Join(lines, meta.newline)
	if len(lines) > 0 {
		body += meta.newline
	}

	out, err := encodeText(body, meta.encoding)
	if err != nil {
		return err
	}

	return os.WriteFile(path, out, 0o644)
}
