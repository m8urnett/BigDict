package adapters

import (
	"os"
	"strings"
)

// plainMetadata records the encoding and newline style detected when a
// plain word-list file was read, so Write can preserve them.
type plainMetadata struct {
	encoding detected
	newline  string // "\r\n" or "\n"
}

// PlainTextLineAdapter handles simple one-word-per-line dictionary formats:
// Custom Dictionary.txt, persdict.dat, default.dic, LTeX external files, and
// path-gated added.txt files.
type PlainTextLineAdapter struct{}

func (PlainTextLineAdapter) Read(path string) (ReadResult, error) {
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

	var words []WordEntry
	for _, line := range splitLines(text) {
		w := strings.TrimSpace(line)
		if w == "" {
			continue
		}
		words = append(words, WordEntry{Text: w, SourcePath: path})
	}

	return ReadResult{
		Words:    words,
		Metadata: plainMetadata{encoding: enc, newline: newline},
	}, nil
}

func (PlainTextLineAdapter) Write(path string, words []string, metadata any) error {
	meta, _ := metadata.(plainMetadata)
	if meta.newline == "" {
		meta.newline = "\n"
	}

	body := strings.Join(words, meta.newline)
	if len(words) > 0 {
		body += meta.newline
	}

	out, err := encodeText(body, meta.encoding)
	if err != nil {
		return err
	}

	return os.WriteFile(path, out, 0o644)
}

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.Split(s, "\n")
}
