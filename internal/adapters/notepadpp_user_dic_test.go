package adapters

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNotepadPPUserDicAdapterUpdatesCount(t *testing.T) {
	path := filepath.Join(t.TempDir(), "UserDic.dic")
	if err := os.WriteFile(path, []byte("2\r\nalpha\r\nbeta\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := NotepadPPUserDicAdapter{}
	result, err := a.Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if err := a.Write(path, []string{"alpha", "beta", "gamma"}, result.Metadata); err != nil {
		t.Fatalf("Write: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(raw), "3\r\n") {
		t.Fatalf("expected updated count and preserved CRLF, got %q", string(raw))
	}
}
