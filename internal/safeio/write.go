// Package safeio adds BigDict's format-aware staging and validation rollback
// to the toolkit's atomic replacement primitive.
package safeio

import (
	"errors"
	"fmt"
	"os"
	"time"

	toolkitpaths "github.com/m8urnett/toolkit/paths"
)

// BackupSuffix returns the preferred timestamped backup path for path.
func BackupSuffix(path string, ts time.Time) string {
	return fmt.Sprintf("%s.bak-%s", path, ts.Format("20060102-150405"))
}

// WriteResult records the original target state needed for rollback and any
// persistent backup created for the user.
type WriteResult struct {
	BackupPath string

	path         string
	originalData []byte
	originalMode os.FileMode
}

// Restore atomically restores the original bytes captured before Write
// replaced the target.
func (r *WriteResult) Restore() error {
	if r == nil {
		return errors.New("missing write result")
	}
	if err := toolkitpaths.SafeWrite(r.path, r.originalData, true); err != nil {
		return err
	}
	return os.Chmod(r.path, r.originalMode.Perm())
}

// Write stages format-specific output, optionally writes a timestamped backup,
// then delegates atomic replacement to toolkit/paths.SafeWrite.
func Write(path string, ts time.Time, backup bool, writeFn func(stagingPath string) error) (*WriteResult, error) {
	normalized, err := toolkitpaths.Normalize(path)
	if err != nil {
		return nil, err
	}

	info, err := os.Lstat(normalized)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("target is not a regular file: %s", normalized)
	}

	originalData, err := os.ReadFile(normalized)
	if err != nil {
		return nil, err
	}
	result := &WriteResult{
		path:         normalized,
		originalData: originalData,
		originalMode: info.Mode(),
	}

	stagingPath := normalized + ".bigdict.render"
	if err := writeFn(stagingPath); err != nil {
		_ = os.Remove(stagingPath)
		return nil, err
	}
	defer func() { _ = os.Remove(stagingPath) }()

	data, err := os.ReadFile(stagingPath)
	if err != nil {
		return nil, err
	}

	if backup {
		backupPath, err := availableBackupPath(normalized, ts)
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(backupPath, originalData, info.Mode().Perm()); err != nil {
			return nil, err
		}
		result.BackupPath = backupPath
	}

	if err := toolkitpaths.SafeWrite(normalized, data, true); err != nil {
		return result, err
	}
	if err := os.Chmod(normalized, info.Mode().Perm()); err != nil {
		if restoreErr := result.Restore(); restoreErr != nil {
			return result, fmt.Errorf("%w; rollback failed: %v", err, restoreErr)
		}
		return result, err
	}

	return result, nil
}

// Restore atomically restores a timestamped backup over path. No second backup
// is created because the failed replacement is not useful recovery material.
func Restore(backupPath, path string) error {
	normalizedBackup, err := toolkitpaths.Normalize(backupPath)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(normalizedBackup)
	if err != nil {
		return err
	}
	info, err := os.Lstat(normalizedBackup)
	if err != nil {
		return err
	}
	if err := toolkitpaths.SafeWrite(path, data, true); err != nil {
		return err
	}
	return os.Chmod(path, info.Mode().Perm())
}

func availableBackupPath(path string, ts time.Time) (string, error) {
	preferred := BackupSuffix(path, ts)
	for index := 0; index < 1000; index++ {
		candidate := preferred
		if index > 0 {
			candidate = fmt.Sprintf("%s-%d", preferred, index)
		}
		_, err := os.Lstat(candidate)
		switch {
		case os.IsNotExist(err):
			return candidate, nil
		case err != nil:
			return "", err
		}
	}
	return "", fmt.Errorf("could not allocate backup name for %s", path)
}
