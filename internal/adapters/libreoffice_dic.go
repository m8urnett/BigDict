package adapters

import (
	"os"
	"strings"
)

// libreOfficeMetadata preserves the LibreOffice user dictionary header
// (e.g. "OOoUserDict1", "lang: <BCP-47>", "type: positive") verbatim.
type libreOfficeMetadata struct {
	encoding detected
	newline  string
	header   []string
}

// LibreOfficeDicAdapter handles LibreOffice user wordbook dictionaries
// (standard.dic and other files under .../wordbook/).
//
// LibreOffice dictionary files begin with a fixed 3-line header:
//
//	OOoUserDict1
//	lang: <code>
//	type: positive
//
// followed by one word per line. If the header cannot be confidently
// recognized, Read returns a warning and Write must be skipped by the
// caller.
type LibreOfficeDicAdapter struct{}

func (LibreOfficeDicAdapter) Read(path string) (ReadResult, error) {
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
	nonEmpty := make([]string, 0, len(lines))
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			nonEmpty = append(nonEmpty, strings.TrimRight(l, "\r"))
		}
	}

	var warnings []Warning
	headerLen := 0
	if len(nonEmpty) >= 3 &&
		strings.HasPrefix(nonEmpty[0], "OOoUserDict") &&
		strings.HasPrefix(nonEmpty[1], "lang:") &&
		strings.HasPrefix(nonEmpty[2], "type:") {
		headerLen = 3
	} else {
		warnings = append(warnings, Warning{
			Path:    path,
			Message: "LibreOffice dictionary header not recognized; format cannot be confidently parsed",
		})
	}

	header := append([]string{}, nonEmpty[:headerLen]...)

	var words []WordEntry
	for _, w := range nonEmpty[headerLen:] {
		words = append(words, WordEntry{Text: strings.TrimSpace(w), SourcePath: path})
	}

	return ReadResult{
		Words:    words,
		Metadata: libreOfficeMetadata{encoding: enc, newline: newline, header: header},
		Warnings: warnings,
	}, nil
}

func (LibreOfficeDicAdapter) Write(path string, words []string, metadata any) error {
	meta, ok := metadata.(libreOfficeMetadata)
	if !ok || len(meta.header) < 3 {
		// Header was never confidently parsed; refuse to write rather
		// than guess at a header.
		return ErrUnrecognizedFormat
	}
	if meta.newline == "" {
		meta.newline = "\n"
	}

	lines := append([]string{}, meta.header...)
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
