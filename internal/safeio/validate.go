package safeio

import "fmt"

// ValidationError describes why a post-write re-read failed to confirm the
// write was successful.
type ValidationError struct {
	Path   string
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed for %s: %s", e.Path, e.Reason)
}

// CheckWordCount validates that the re-read word count matches what was
// written, and that the file isn't unexpectedly empty when a non-empty
// list was written.
func CheckWordCount(path string, wantWords []string, gotWords []string) error {
	if len(wantWords) > 0 && len(gotWords) == 0 {
		return &ValidationError{Path: path, Reason: "file became unexpectedly empty"}
	}
	if len(gotWords) != len(wantWords) {
		return &ValidationError{
			Path:   path,
			Reason: fmt.Sprintf("word count mismatch: wrote %d, re-read %d", len(wantWords), len(gotWords)),
		}
	}

	want := make(map[string]int, len(wantWords))
	for _, w := range wantWords {
		want[w]++
	}
	for _, w := range gotWords {
		want[w]--
	}
	for _, count := range want {
		if count != 0 {
			return &ValidationError{Path: path, Reason: "re-read words do not match written words"}
		}
	}

	return nil
}
