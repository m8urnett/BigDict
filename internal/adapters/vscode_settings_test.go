package adapters

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVSCodeSettingsJsonAdapterTargetedEdit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")

	original := `{
  // a comment that must survive
  "editor.fontSize": 14,
  "cSpell.userWords": [
    "alpha",
    // "commented-out-word" must not be read
    "beta"
  ],
  "files.autoSave": "onFocusChange",
}
`
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	a := VSCodeSettingsJsonAdapter{}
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

	if !strings.Contains(text, "// a comment that must survive") {
		t.Fatalf("expected comment to be preserved, got: %q", text)
	}
	if !strings.Contains(text, `"editor.fontSize": 14`) {
		t.Fatalf("expected unrelated setting to be preserved, got: %q", text)
	}
	if !strings.Contains(text, `"files.autoSave": "onFocusChange"`) {
		t.Fatalf("expected unrelated setting to be preserved, got: %q", text)
	}
	if !strings.Contains(text, `"gamma"`) {
		t.Fatalf("expected merged word to appear, got: %q", text)
	}
}

func TestVSCodeSettingsJsonAdapterSkipsWhenKeyMissing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")

	original := `{"editor.fontSize": 14}`
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	a := VSCodeSettingsJsonAdapter{}
	if _, err := a.Read(path); err == nil {
		t.Fatal("expected Read to fail when cSpell.userWords does not exist")
	}
}

func TestVSCodeSettingsJsonAdapterUpdatesLTeXDictionaries(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	original := `{
  "cSpell.userWords": ["cspellword"],
  "ltex.dictionary": {
    "en-US": ["ltexword", ":/tmp/ltex.txt"],
    "de-DE": ["Fachwort"]
  }
}`
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	a := VSCodeSettingsJsonAdapter{}
	result, err := a.Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(result.Words) != 3 {
		t.Fatalf("got %d inline words, want 3", len(result.Words))
	}
	if err := a.Write(path, []string{"alpha", "beta"}, result.Metadata); err != nil {
		t.Fatalf("Write: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if strings.Count(text, `"alpha"`) != 3 {
		t.Fatalf("expected all three inline arrays to be synchronized, got %q", text)
	}
	if !strings.Contains(text, `":/tmp/ltex.txt"`) {
		t.Fatalf("expected external LTeX reference to be preserved, got %q", text)
	}
}
