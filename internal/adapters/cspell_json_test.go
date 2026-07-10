package adapters

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCSpellJsonAdapterTargetedEdit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cspell.json")

	original := `{
  "version": "0.2",
  "words": [
    "alpha",
    "beta"
  ],
  "language": "en"
}
`
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	a := CSpellJsonAdapter{}
	result, err := a.Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(result.Words) != 2 {
		t.Fatalf("got %d words, want 2", len(result.Words))
	}

	if err := a.Write(path, []string{"alpha", "beta", "gamma"}, result.Metadata); err != nil {
		t.Fatalf("Write: %v", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.Contains(text, `"language": "en"`) {
		t.Fatalf("expected unrelated field to be preserved, got: %q", text)
	}
	if !strings.Contains(text, `"gamma"`) {
		t.Fatalf("expected merged word to appear, got: %q", text)
	}
}

func TestCSpellJsonAdapterPreservesImportsAndDefinitions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cspell.json")

	original := `{
  "words": ["alpha"],
  "import": ["./base.json"],
  "dictionaryDefinitions": [
    {"name": "mine", "path": "./mine.txt", "addWords": true}
  ],
}
`
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	a := CSpellJsonAdapter{}
	result, err := a.Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if err := a.Write(path, []string{"alpha", "beta"}, result.Metadata); err != nil {
		t.Fatalf("Write: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.Contains(text, `"import": ["./base.json"]`) || !strings.Contains(text, `"dictionaryDefinitions"`) {
		t.Fatalf("expected complex fields to survive targeted update, got %q", text)
	}
}
