package adapters

import (
	"os"
	"strings"
)

// vimMetadata preserves encoding/newline style and any leading comment
// lines (lines starting with "#" or "##") found in a Vim/Neovim .add file.
type vimMetadata struct {
	encoding detected
	newline  string
	comments []string
}

// VimSpellAddAdapter handles Vim/Neovim spell add files (en.utf-8.add,
// *.utf-8.add). It never writes the compiled .spl sidecar file; the
// pipeline is responsible for emitting the ":mkspell!" rebuild note after a
// successful write.
type VimSpellAddAdapter struct{}

func (VimSpellAddAdapter) Read(path string) (ReadResult, error) {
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

	var comments []string
	var words []WordEntry
	inComments := true
	for _, line := range splitLines(text) {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if inComments && strings.HasPrefix(trimmed, "#") {
			comments = append(comments, trimmed)
			continue
		}
		inComments = false
		words = append(words, WordEntry{Text: trimmed, SourcePath: path})
	}

	return ReadResult{
		Words:    words,
		Metadata: vimMetadata{encoding: enc, newline: newline, comments: comments},
	}, nil
}

func (VimSpellAddAdapter) Write(path string, words []string, metadata any) error {
	meta, _ := metadata.(vimMetadata)
	if meta.newline == "" {
		meta.newline = "\n"
	}

	lines := append([]string{}, meta.comments...)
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
