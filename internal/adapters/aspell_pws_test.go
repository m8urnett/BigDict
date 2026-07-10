package adapters

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAspellPersonalDictionaryAdapterRewritesCount(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".aspell.en.pws")

	original := "personal_ws-1.1 en 2 utf-8\nalpha\nbeta\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	a := AspellPersonalDictionaryAdapter{}
	result, err := a.Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(result.Words) != 2 {
		t.Fatalf("got %d words, want 2", len(result.Words))
	}

	merged := []string{"alpha", "beta", "gamma"}
	if err := a.Write(path, merged, result.Metadata); err != nil {
		t.Fatalf("Write: %v", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	header := strings.SplitN(string(raw), "\n", 2)[0]
	want := "personal_ws-1.1 en 3 utf-8"
	if header != want {
		t.Fatalf("header = %q, want %q (count must match merged word list length)", header, want)
	}
}

func TestAspellPersonalDictionaryAdapterRejectsMissingHeader(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".aspell.en.pws")

	if err := os.WriteFile(path, []byte("alpha\nbeta\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := AspellPersonalDictionaryAdapter{}
	if _, err := a.Read(path); err == nil {
		t.Fatal("expected Read to fail without a personal_ws header")
	}
}
