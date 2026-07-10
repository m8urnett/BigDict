package adapters

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfficeDicAdapterPreservesLIDHeader(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "CUSTOM.DIC")

	original := "#LID 1033\r\nalpha\r\nbeta\r\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	a := OfficeDicAdapter{}
	result, err := a.Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(result.Words) != 2 {
		t.Fatalf("got %d words, want 2 (header line must not be parsed as a word)", len(result.Words))
	}

	if err := a.Write(path, []string{"alpha", "beta", "gamma"}, result.Metadata); err != nil {
		t.Fatalf("Write: %v", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(raw), "#LID 1033") {
		t.Fatalf("expected #LID header to be preserved at top of file, got: %q", string(raw))
	}

	reRead, err := a.Read(path)
	if err != nil {
		t.Fatalf("re-read: %v", err)
	}
	if len(reRead.Words) != 3 {
		t.Fatalf("re-read got %d words, want 3", len(reRead.Words))
	}
}
