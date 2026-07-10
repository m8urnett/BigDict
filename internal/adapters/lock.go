package adapters

import (
	"errors"
	"syscall"
)

// ERROR_SHARING_VIOLATION is returned by Windows when a file is opened
// exclusively by another process (e.g. a running browser holding its
// dictionary file open).
const errnoSharingViolation = syscall.Errno(32)

// asLockedErr converts a sharing-violation OS error into ErrLocked, leaving
// other errors unchanged.
func asLockedErr(err error) error {
	if err == nil {
		return nil
	}
	var errno syscall.Errno
	if errors.As(err, &errno) && errno == errnoSharingViolation {
		return ErrLocked
	}
	return err
}
