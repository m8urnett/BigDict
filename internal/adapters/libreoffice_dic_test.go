package adapters

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLibreOfficeDicAdapterPreservesHeader(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "standard.dic")

	original := "OOoUserDict1\nlang: <none>\ntype: positive\nalpha\nbeta\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	a := LibreOfficeDicAdapter{}
	result, err := a.Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(result.Words) != 2 {
		t.Fatalf("got %d words, want 2", len(result.Words))
	}
	if len(result.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", result.Warnings)
	}

	if err := a.Write(path, []string{"alpha", "beta", "gamma"}, result.Metadata); err != nil {
		t.Fatalf("Write: %v", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.HasPrefix(text, "OOoUserDict1\nlang: <none>\ntype: positive\n") {
		t.Fatalf("expected header to be preserved verbatim, got: %q", text)
	}
}

func TestLibreOfficeDicAdapterSkipsUnrecognizedHeader(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "standard.dic")

	original := "alpha\nbeta\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	a := LibreOfficeDicAdapter{}
	result, err := a.Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(result.Warnings) == 0 {
		t.Fatal("expected a warning about unrecognized header")
	}

	if err := a.Write(path, []string{"alpha", "beta"}, result.Metadata); err == nil {
		t.Fatal("expected Write to refuse when header was never confidently parsed")
	}
}
