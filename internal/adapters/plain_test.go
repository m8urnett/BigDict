package adapters

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlainTextLineAdapterRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Custom Dictionary.txt")

	original := "alpha\r\nbeta\r\ngamma\r\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	a := PlainTextLineAdapter{}
	result, err := a.Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(result.Words) != 3 {
		t.Fatalf("got %d words, want 3", len(result.Words))
	}

	merged := []string{"alpha", "beta", "delta", "gamma"}
	if err := a.Write(path, merged, result.Metadata); err != nil {
		t.Fatalf("Write: %v", err)
	}

	reRead, err := a.Read(path)
	if err != nil {
		t.Fatalf("re-read: %v", err)
	}
	if len(reRead.Words) != 4 {
		t.Fatalf("re-read got %d words, want 4", len(reRead.Words))
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "\r\n") {
		t.Fatalf("expected CRLF newline style to be preserved, got: %q", string(raw))
	}
}
