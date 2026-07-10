package adapters

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCSpellWordListPreservesDirectives(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom-words.txt")
	original := "# keep this comment\n!forbidden\nalpha\nfoo+\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	a := CSpellWordListAdapter{}
	result, err := a.Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(result.Words) != 1 || result.Words[0].Text != "alpha" {
		t.Fatalf("unexpected plain words: %#v", result.Words)
	}
	if err := a.Write(path, []string{"alpha", "beta"}, result.Metadata); err != nil {
		t.Fatalf("Write: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, expected := range []string{"# keep this comment", "!forbidden", "foo+", "alpha", "beta"} {
		if !strings.Contains(text, expected) {
			t.Fatalf("expected %q to be preserved/written in %q", expected, text)
		}
	}
}
