// Package adapters reads and writes dictionary files in their native
// per-application formats, preserving format-specific metadata across a
// read/merge/write round trip.
package adapters

import "errors"

// ErrLocked indicates the target file is held open (sharing violation) by
// another process and should be treated as a per-target warning, not a
// fatal error.
var ErrLocked = errors.New("file is locked by another process")

// ErrUnrecognizedFormat indicates a file's format-specific structure
// (header, JSON shape, etc.) could not be confidently parsed, so the
// adapter is refusing to write rather than guess.
var ErrUnrecognizedFormat = errors.New("file format could not be confidently parsed")

// ErrFieldNotFound indicates the expected target field/array (e.g.
// cSpell.userWords) does not exist in the file, so per spec the adapter
// must skip rather than create it.
var ErrFieldNotFound = errors.New("target field not found")

// WordEntry is one word read from a dictionary file.
type WordEntry struct {
	Text       string
	SourcePath string
}

// Warning is a non-fatal, per-target issue surfaced during read or write.
type Warning struct {
	Path    string
	Message string
}

// ReadResult is the outcome of reading one dictionary file.
type ReadResult struct {
	Words    []WordEntry
	Metadata any
	Warnings []Warning
}

// Adapter reads and writes one dictionary file format. Metadata returned
// from Read should be passed back into Write so format-specific headers,
// encodings, and unrelated fields are preserved.
type Adapter interface {
	Read(path string) (ReadResult, error)
	Write(path string, words []string, metadata any) error
}
