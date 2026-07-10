package adapters

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// aspellMetadata preserves the Aspell personal dictionary header line:
//
//	personal_ws-1.1 <lang> <count> [<charset>]
//
// The word count field is rewritten on Write to match the merged list.
type aspellMetadata struct {
	encoding   detected
	newline    string
	lang       string
	charset    string // optional trailing field, empty if absent
	hasCharset bool
}

// AspellPersonalDictionaryAdapter handles GNU Aspell personal word lists
// (.aspell.*.pws). It never touches .multi composition files — discovery
// is responsible for excluding those before this adapter is invoked.
type AspellPersonalDictionaryAdapter struct{}

func (AspellPersonalDictionaryAdapter) Read(path string) (ReadResult, error) {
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
	if len(lines) == 0 || !strings.HasPrefix(strings.TrimSpace(lines[0]), "personal_ws-") {
		return ReadResult{}, fmt.Errorf("%w: missing personal_ws header", ErrUnrecognizedFormat)
	}

	fields := strings.Fields(strings.TrimSpace(lines[0]))
	if len(fields) < 3 {
		return ReadResult{}, fmt.Errorf("%w: malformed personal_ws header", ErrUnrecognizedFormat)
	}

	meta := aspellMetadata{
		encoding: enc,
		newline:  newline,
		lang:     fields[1],
	}
	if len(fields) >= 4 {
		meta.charset = fields[3]
		meta.hasCharset = true
	}

	var words []WordEntry
	for _, line := range lines[1:] {
		w := strings.TrimSpace(line)
		if w == "" {
			continue
		}
		words = append(words, WordEntry{Text: w, SourcePath: path})
	}

	return ReadResult{Words: words, Metadata: meta}, nil
}

func (AspellPersonalDictionaryAdapter) Write(path string, words []string, metadata any) error {
	meta, ok := metadata.(aspellMetadata)
	if !ok || meta.lang == "" {
		return ErrUnrecognizedFormat
	}
	if meta.newline == "" {
		meta.newline = "\n"
	}

	header := "personal_ws-1.1 " + meta.lang + " " + strconv.Itoa(len(words))
	if meta.hasCharset {
		header += " " + meta.charset
	}

	lines := append([]string{header}, words...)
	body := strings.Join(lines, meta.newline) + meta.newline

	out, err := encodeText(body, meta.encoding)
	if err != nil {
		return err
	}

	return os.WriteFile(path, out, 0o644)
}
