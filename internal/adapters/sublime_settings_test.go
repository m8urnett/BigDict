package adapters

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSublimeSettingsAdapterPreservesIgnoredWords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Preferences.sublime-settings")
	original := `{
  // keep this comment
  "added_words": ["alpha"],
  "ignored_words": ["intentional"]
}`
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	a := SublimeSettingsJsonAdapter{}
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
	if !strings.Contains(text, `"ignored_words": ["intentional"]`) || !strings.Contains(text, `"beta"`) {
		t.Fatalf("unexpected targeted edit result: %q", text)
	}
}
