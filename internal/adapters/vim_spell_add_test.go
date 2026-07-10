package adapters

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVimSpellAddAdapterRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "en.utf-8.add")

	original := "alpha\nbeta\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	a := VimSpellAddAdapter{}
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

	reRead, err := a.Read(path)
	if err != nil {
		t.Fatalf("re-read: %v", err)
	}
	if len(reRead.Words) != 3 {
		t.Fatalf("re-read got %d words, want 3", len(reRead.Words))
	}

	if _, err := os.Stat(path + ".spl"); err == nil {
		t.Fatal("adapter must never write a compiled .spl file")
	}
}
