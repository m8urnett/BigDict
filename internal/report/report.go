// Package report accumulates pipeline state across discovery, merge, and
// write, then prints the final console summary and derives the process
// exit code.
package report

import (
	"errors"
	"fmt"
	"io"
	"strings"

	toolkiterrors "github.com/m8urnett/toolkit/errors"
	toolkitlog "github.com/m8urnett/toolkit/log"
)

// Exit codes follow the shared toolkit/coding-standards contract.
const (
	ExitSuccess         = toolkiterrors.ExitSuccess
	ExitPartialSuccess  = toolkiterrors.ExitFindings
	ExitNoUsableTargets = toolkiterrors.ExitInput
	ExitAllParseFailed  = toolkiterrors.ExitParseData
	ExitAllWriteFailed  = toolkiterrors.ExitOutput
	ExitInternalError   = toolkiterrors.ExitInternal
)

// UpdatedTarget records one target that was (or, in show mode, would
// be) successfully written.
type UpdatedTarget struct {
	AppName string
	Path    string
}

// Contribution records the valid words read from one dictionary.
type Contribution struct {
	AppName string
	Path    string
	Words   []string
}

// Report accumulates everything needed to print the final summary and
// compute the exit code.
type Report struct {
	List      bool
	Verbose   bool
	Clean     bool
	BasePath  string
	MinLength int
	MaxLength int

	TotalDiscovered int
	WritableCount   int
	SkippedUnsafe   int
	SkippedExcluded int
	LockedCount     int

	TotalWordsRead   int
	UniqueWords      int
	RejectedLines    int
	RejectedByLength int
	BaseWordsRead    int

	Updated       []UpdatedTarget
	Contributions []Contribution
	Warnings      []string
	BackupPaths   []string
	Notes         []string

	AddedWords         []string
	AddAlreadyPresent  []string
	DeletedWords       []string
	DeleteMissingWords []string

	WritableEligibleCount int // targets that qualified for write attempt
	WriteFailedCount      int
	ParseFailedCount      int
	ParseAttemptedCount   int
	Fatal                 error
}

func (r *Report) AddWarning(msg string) {
	r.Warnings = append(r.Warnings, msg)
}

func (r *Report) AddNote(msg string) {
	r.Notes = append(r.Notes, msg)
}

// ExitCode derives the process exit code from accumulated state, per the
// spec's exit code table.
func (r *Report) ExitCode() int {
	if r.Fatal != nil {
		var standard *toolkiterrors.Error
		if errors.As(r.Fatal, &standard) {
			return standard.ExitCode
		}
		return ExitInternalError
	}
	if r.TotalDiscovered == 0 {
		return ExitNoUsableTargets
	}
	if r.ParseAttemptedCount > 0 && r.ParseFailedCount == r.ParseAttemptedCount {
		return ExitAllParseFailed
	}
	if r.WritableEligibleCount > 0 && r.WriteFailedCount == r.WritableEligibleCount {
		return ExitAllWriteFailed
	}
	if len(r.Warnings) > 0 || r.WriteFailedCount > 0 || r.ParseFailedCount > 0 {
		return ExitPartialSuccess
	}
	return ExitSuccess
}

// Print writes result data to stdout and diagnostics to stderr.
func (r *Report) Print(stdout, stderr io.Writer) {
	logger := &toolkitlog.Logger{Stdout: stdout, Stderr: stderr}
	var b strings.Builder

	b.WriteString("BigDict\n\n")

	if r.List {
		b.WriteString("Show mode: no files were modified.\n\n")
	}

	if r.Clean {
		if r.List {
			b.WriteString("Clean mode: canonical rewrite was checked, not written.\n\n")
		} else {
			b.WriteString("Clean mode: dictionaries were normalized, deduped, sorted, and validated before release.\n\n")
		}
	}

	b.WriteString("Discovered:\n")
	fmt.Fprintf(&b, "  %d targets\n", r.TotalDiscovered)
	fmt.Fprintf(&b, "  %d writable\n", r.WritableCount)
	fmt.Fprintf(&b, "  %d skipped unsafe/untrusted\n", r.SkippedUnsafe)
	fmt.Fprintf(&b, "  %d skipped exclusion\n", r.SkippedExcluded)
	fmt.Fprintf(&b, "  %d locked\n", r.LockedCount)
	b.WriteString("\n")

	b.WriteString("Merged:\n")
	fmt.Fprintf(&b, "  %d total words read\n", r.TotalWordsRead)
	if r.BasePath != "" {
		fmt.Fprintf(&b, "  %d base words read\n", r.BaseWordsRead)
	}
	fmt.Fprintf(&b, "  %d unique words\n", r.UniqueWords)
	fmt.Fprintf(&b, "  %d rejected invalid lines\n", r.RejectedLines)
	if r.MinLength > 0 || r.MaxLength > 0 {
		fmt.Fprintf(&b, "  %d outside length %s\n", r.RejectedByLength, formatLengthRange(r.MinLength, r.MaxLength))
	}
	b.WriteString("\n")

	if len(r.AddedWords) > 0 || len(r.AddAlreadyPresent) > 0 ||
		len(r.DeletedWords) > 0 || len(r.DeleteMissingWords) > 0 {
		b.WriteString("Requested changes:\n")
		fmt.Fprintf(&b, "  %d inserted\n", len(r.AddedWords))
		fmt.Fprintf(&b, "  %d already present\n", len(r.AddAlreadyPresent))
		fmt.Fprintf(&b, "  %d trimmed\n", len(r.DeletedWords))
		fmt.Fprintf(&b, "  %d not present for trim\n", len(r.DeleteMissingWords))
		b.WriteString("\n")
	}

	if r.List {
		b.WriteString("Eligible targets:\n")
	} else {
		b.WriteString("Updated:\n")
	}
	for _, u := range r.Updated {
		fmt.Fprintf(&b, "  %s %s\n", u.AppName, u.Path)
	}
	b.WriteString("\n")

	if !r.List && len(r.BackupPaths) > 0 {
		b.WriteString("Backups:\n")
		for _, bp := range r.BackupPaths {
			fmt.Fprintf(&b, "  %s\n", bp)
		}
		b.WriteString("\n")
	}

	if r.Verbose && len(r.Contributions) > 0 {
		b.WriteString("Contributions:\n")
		for _, c := range r.Contributions {
			fmt.Fprintf(&b, "  %s %s\n", c.AppName, c.Path)
			if len(c.Words) == 0 {
				b.WriteString("    (none)\n")
				continue
			}
			for _, word := range c.Words {
				fmt.Fprintf(&b, "    %s\n", word)
			}
		}
		b.WriteString("\n")
	}

	logger.Data("%s", strings.TrimSuffix(b.String(), "\n"))
	for _, warning := range r.Warnings {
		_, _ = fmt.Fprintf(stderr, "* %s\n", warning)
	}
	for _, note := range r.Notes {
		logger.Diagnostic("%s", note)
	}
	if r.Fatal != nil {
		_, _ = fmt.Fprintf(stderr, "fatal error: %v\n", r.Fatal)
	}
}

func formatLengthRange(minLength, maxLength int) string {
	switch {
	case minLength > 0 && maxLength > 0 && minLength == maxLength:
		return fmt.Sprintf("%d", minLength)
	case minLength > 0 && maxLength > 0:
		return fmt.Sprintf("%d..%d", minLength, maxLength)
	case minLength > 0:
		return fmt.Sprintf("%d..", minLength)
	default:
		return fmt.Sprintf("..%d", maxLength)
	}
}
