package adapters

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type countedWordListMetadata struct {
	encoding detected
	newline  string
}

// NotepadPPUserDicAdapter handles DSpellCheck's UserDic.dic and per-language
// *.usr files. Both are Hunspell add-on dictionaries with a decimal word count
// on the first line followed by one entry per line.
type NotepadPPUserDicAdapter struct{}

func (NotepadPPUserDicAdapter) Read(path string) (ReadResult, error) {
	raw, err := readFile(path)
	if err != nil {
		return ReadResult{}, err
	}
	enc := detectEncoding(raw)
	if strings.EqualFold(filepath.Ext(path), ".usr") && enc.enc == encANSI {
		return ReadResult{}, fmt.Errorf("%w: non-UTF-8 .usr encoding requires its matching Hunspell SET declaration", ErrUnrecognizedFormat)
	}
	text, err := decodeText(raw, enc)
	if err != nil {
		return ReadResult{}, err
	}
	newline := "\n"
	if strings.Contains(text, "\r\n") {
		newline = "\r\n"
	}
	lines := splitLines(text)
	if len(lines) == 0 {
		return ReadResult{}, ErrUnrecognizedFormat
	}
	count, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	if err != nil || count < 0 {
		return ReadResult{}, fmt.Errorf("%w: invalid DSpellCheck word count", ErrUnrecognizedFormat)
	}

	var words []WordEntry
	for _, line := range lines[1:] {
		word := strings.TrimSpace(line)
		if word != "" {
			words = append(words, WordEntry{Text: word, SourcePath: path})
		}
	}
	if count != len(words) {
		return ReadResult{}, fmt.Errorf("%w: DSpellCheck count is %d but file contains %d words", ErrUnrecognizedFormat, count, len(words))
	}
	return ReadResult{
		Words:    words,
		Metadata: countedWordListMetadata{encoding: enc, newline: newline},
	}, nil
}

func (NotepadPPUserDicAdapter) Write(path string, words []string, metadata any) error {
	meta, ok := metadata.(countedWordListMetadata)
	if !ok {
		return ErrUnrecognizedFormat
	}
	if meta.newline == "" {
		meta.newline = "\n"
	}
	lines := append([]string{strconv.Itoa(len(words))}, words...)
	body := strings.Join(lines, meta.newline) + meta.newline
	out, err := encodeText(body, meta.encoding)
	if err != nil {
		return err
	}
	return os.WriteFile(path, out, 0o644)
}
