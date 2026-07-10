package safeio

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBackupAndRestore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "CUSTOM.DIC")

	if err := os.WriteFile(path, []byte("alpha\nbeta\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	ts := time.Date(2026, 6, 19, 11, 30, 12, 0, time.UTC)
	result, err := Write(path, ts, true, func(stagingPath string) error {
		return os.WriteFile(stagingPath, []byte("new\n"), 0o644)
	})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}

	wantSuffix := ".bak-20260619-113012"
	if !strings.HasSuffix(result.BackupPath, wantSuffix) {
		t.Fatalf("backup path = %q, want suffix %q", result.BackupPath, wantSuffix)
	}

	if _, err := os.Stat(result.BackupPath); err != nil {
		t.Fatalf("backup file does not exist: %v", err)
	}

	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != "new\n" {
		t.Fatalf("written content = %q, want %q", string(written), "new\n")
	}

	if err := Restore(result.BackupPath, path); err != nil {
		t.Fatalf("Restore: %v", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "alpha\nbeta\n" {
		t.Fatalf("restored content = %q, want %q", string(raw), "alpha\nbeta\n")
	}
}

func TestWriteUsesNonConflictingBackupNames(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "CUSTOM.DIC")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	ts := time.Date(2026, 6, 19, 11, 30, 12, 0, time.UTC)
	if err := os.WriteFile(BackupSuffix(path, ts), []byte("existing"), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := Write(path, ts, true, func(stagingPath string) error {
		return os.WriteFile(stagingPath, []byte("new"), 0o644)
	})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if !strings.HasSuffix(result.BackupPath, ".bak-20260619-113012-1") {
		t.Fatalf("backup path = %q, want collision suffix -1", result.BackupPath)
	}
}

func TestWriteSkipsPersistentBackupWhenDisabled(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "CUSTOM.DIC")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	ts := time.Date(2026, 6, 19, 11, 30, 12, 0, time.UTC)
	result, err := Write(path, ts, false, func(stagingPath string) error {
		return os.WriteFile(stagingPath, []byte("new"), 0o644)
	})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if result.BackupPath != "" {
		t.Fatalf("BackupPath = %q, want empty", result.BackupPath)
	}
	if _, err := os.Stat(BackupSuffix(path, ts)); !os.IsNotExist(err) {
		t.Fatalf("backup stat error = %v, want not exist", err)
	}

	if err := result.Restore(); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "old" {
		t.Fatalf("restored content = %q, want old", string(raw))
	}
}

func TestWriteLeavesOriginalUntouchedWhenRendererFails(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "CUSTOM.DIC")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	writeErr := errors.New("boom")
	_, err := Write(path, time.Now(), false, func(string) error {
		return writeErr
	})
	if !errors.Is(err, writeErr) {
		t.Fatalf("Write error = %v, want %v", err, writeErr)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "old" {
		t.Fatalf("original should be untouched on failure, got %q", raw)
	}
}

func TestBackupSuffixFormat(t *testing.T) {
	ts := time.Date(2026, 6, 19, 11, 30, 12, 0, time.UTC)
	got := BackupSuffix(`C:\dict\CUSTOM.DIC`, ts)
	want := `C:\dict\CUSTOM.DIC.bak-20260619-113012`
	if got != want {
		t.Fatalf("BackupSuffix() = %q, want %q", got, want)
	}
}
