// Package pipeline wires discovery, classification, read, merge, and write
// into the end-to-end BigDict workflow.
package pipeline

import (
	"errors"
	"path/filepath"
	"strings"
	"time"

	"github.com/m8urnett/BigDict/internal/adapters"
	"github.com/m8urnett/BigDict/internal/classify"
	"github.com/m8urnett/BigDict/internal/discovery"
	"github.com/m8urnett/BigDict/internal/report"
	"github.com/m8urnett/BigDict/internal/safeio"
	"github.com/m8urnett/BigDict/internal/target"
	"github.com/m8urnett/BigDict/internal/words"
	toolkiterrors "github.com/m8urnett/toolkit/errors"
)

// Options controls pipeline behavior.
type Options struct {
	ScanAppData bool
	List        bool
	Backup      bool
	Verbose     bool
	BasePath    string
	MinLength   int
	MaxLength   int
	Clean       bool
	InsertTerms []string
	LoadFiles   []string
	TrimTerms   []string
}

// Run executes the full discover -> classify -> read -> merge -> write ->
// validate workflow and returns the accumulated report.
func Run(opts Options) *report.Report {
	rep := &report.Report{
		List:      opts.List,
		Verbose:   opts.Verbose,
		Clean:     opts.Clean,
		BasePath:  opts.BasePath,
		MinLength: opts.MinLength,
		MaxLength: opts.MaxLength,
	}

	env, err := discovery.ResolveEnv()
	if err != nil {
		rep.Fatal = err
		return rep
	}

	var allWords []string
	if opts.BasePath != "" {
		allWords = append(allWords, readBaseFile(opts, rep)...)
		if rep.Fatal != nil {
			return rep
		}
	}

	disc := discovery.Discover(env, opts.ScanAppData)
	for _, w := range disc.Warnings {
		rep.AddWarning(w.Message)
	}

	rep.TotalDiscovered = len(disc.Targets)
	if rep.TotalDiscovered == 0 {
		return rep
	}

	classifyAmbiguous(disc.Targets, rep)

	type readEntry struct {
		t        target.Target
		metadata any
	}
	var eligible []readEntry

	for _, t := range disc.Targets {
		switch t.Kind {
		case target.ExclusionDictionary, target.CandidateUnsafe, target.Unsupported:
			if t.Kind != target.ExclusionDictionary {
				rep.SkippedUnsafe++
			} else {
				rep.SkippedExcluded++
			}
			continue
		}

		if !t.Readable() {
			continue
		}
		if t.Eligible() {
			rep.WritableCount++
		}

		adapter := adapters.For(t.Format)
		if adapter == nil {
			rep.AddWarning("unsupported format: " + t.Path)
			continue
		}

		rep.ParseAttemptedCount++
		result, err := adapter.Read(t.Path)
		if err != nil {
			switch {
			case errors.Is(err, adapters.ErrLocked):
				rep.LockedCount++
				rep.AddWarning("locked: " + t.Path + " (close the app and rerun BigDict)")
			case errors.Is(err, adapters.ErrFieldNotFound):
				// Missing optional dictionary fields are a normal skip. This
				// can still occur if a config changes after discovery.
			case errors.Is(err, adapters.ErrUnrecognizedFormat):
				rep.AddWarning("format could not be confidently parsed, skipped: " + t.Path + ": " + err.Error())
			default:
				rep.ParseFailedCount++
				rep.AddWarning("parse failed: " + t.Path + ": " + err.Error())
			}
			continue
		}
		for _, w := range result.Warnings {
			rep.AddWarning(w.Message)
		}

		if len(result.Words) == 0 {
			rep.AddWarning("empty dictionary: " + t.Path)
		}

		var contributed []string
		for _, we := range result.Words {
			rep.TotalWordsRead++
			n, ok := normalizeSourceWord(we.Text, opts, rep)
			if !ok {
				continue
			}
			allWords = append(allWords, n)
			contributed = append(contributed, n)
		}

		if opts.Verbose {
			rep.Contributions = append(rep.Contributions, report.Contribution{
				AppName: t.AppName,
				Path:    t.Path,
				Words:   words.Sort(words.Dedupe(contributed)),
			})
		}

		if t.Eligible() {
			eligible = append(eligible, readEntry{t: t, metadata: result.Metadata})
		}
	}

	if rep.ParseAttemptedCount > 0 && rep.ParseFailedCount == rep.ParseAttemptedCount {
		return rep
	}

	merged := words.Sort(words.Dedupe(allWords))
	merged = applyMutations(merged, opts, rep)
	if rep.Fatal != nil {
		return rep
	}
	rep.UniqueWords = len(merged)

	now := time.Now()
	for _, e := range eligible {
		t := e.t
		adapter := adapters.For(t.Format)

		if opts.List {
			rep.Updated = append(rep.Updated, report.UpdatedTarget{AppName: t.AppName, Path: t.Path})
			continue
		}

		writeResult, writeErr := safeio.Write(t.Path, now, opts.Backup, func(tmpPath string) error {
			return adapter.Write(tmpPath, merged, e.metadata)
		})
		if writeResult != nil && writeResult.BackupPath != "" {
			rep.BackupPaths = append(rep.BackupPaths, writeResult.BackupPath)
		}
		if writeErr != nil {
			rep.WriteFailedCount++
			rep.AddWarning("write failed: " + t.Path + ": " + writeErr.Error())
			continue
		}
		if writeResult == nil {
			rep.Fatal = errors.New("write succeeded without result: " + t.Path)
			return rep
		}

		readBack, err := adapter.Read(t.Path)
		var gotWords []string
		for _, we := range readBack.Words {
			gotWords = append(gotWords, we.Text)
		}

		if err != nil {
			if restoreErr := writeResult.Restore(); restoreErr != nil {
				rep.Fatal = restoreErr
				return rep
			}
			rep.WriteFailedCount++
			rep.AddWarning("write succeeded but re-read failed, restored original file: " + t.Path)
			continue
		}

		if vErr := safeio.CheckWordCount(t.Path, merged, gotWords); vErr != nil {
			if restoreErr := writeResult.Restore(); restoreErr != nil {
				rep.Fatal = restoreErr
				return rep
			}
			rep.WriteFailedCount++
			rep.AddWarning(vErr.Error() + ", restored original file")
			continue
		}

		rep.Updated = append(rep.Updated, report.UpdatedTarget{AppName: t.AppName, Path: t.Path})

		if t.Format == target.VimSpellAdd {
			rep.AddNote("Vim/Neovim may require :mkspell! to rebuild the compiled .spl file for " + t.Path)
		}
	}

	rep.WritableEligibleCount = len(eligible)
	if rep.WritableEligibleCount > 0 && !opts.List && rep.WriteFailedCount == rep.WritableEligibleCount {
		return rep
	}

	return rep
}

func applyMutations(merged []string, opts Options, rep *report.Report) []string {
	deleteTerms := normalizeMutationTerms("trim", opts.TrimTerms, opts, rep)
	addTerms := normalizeMutationTerms("insert", opts.InsertTerms, opts, rep)
	addTerms = append(addTerms, readLoadFiles(opts.LoadFiles, opts, rep)...)
	addTerms = words.Sort(words.Dedupe(addTerms))
	if rep.Fatal != nil {
		return merged
	}

	merged = deleteWords(merged, deleteTerms, rep)
	merged = addWords(merged, addTerms, rep)

	return words.Sort(words.Dedupe(merged))
}

func readBaseFile(opts Options, rep *report.Report) []string {
	result, err := (adapters.PlainTextLineAdapter{}).Read(opts.BasePath)
	if err != nil {
		rep.Fatal = toolkiterrors.New(
			toolkiterrors.ExitInput,
			toolkiterrors.CodeInputNotFound,
			"could not read base",
			opts.BasePath,
			"Verify the base file exists and is readable.",
			err,
		)
		return nil
	}
	for _, w := range result.Warnings {
		rep.AddWarning(w.Message)
	}

	var out []string
	for _, entry := range result.Words {
		rep.TotalWordsRead++
		rep.BaseWordsRead++
		normalized, ok := normalizeSourceWord(entry.Text, opts, rep)
		if !ok {
			continue
		}
		out = append(out, normalized)
	}

	if opts.Verbose {
		rep.Contributions = append(rep.Contributions, report.Contribution{
			AppName: "Base",
			Path:    opts.BasePath,
			Words:   words.Sort(words.Dedupe(out)),
		})
	}

	return words.Sort(words.Dedupe(out))
}

func normalizeMutationTerms(kind string, terms []string, opts Options, rep *report.Report) []string {
	var out []string
	for _, term := range terms {
		normalized, ok := words.Normalize(term)
		if !ok {
			rep.RejectedLines++
			rep.AddWarning("invalid " + kind + " term skipped: " + term)
			continue
		}
		if !withinLengthRange(normalized, opts) {
			rep.RejectedByLength++
			rep.AddWarning(kind + " term outside --length range skipped: " + term)
			continue
		}
		out = append(out, normalized)
	}
	return words.Sort(words.Dedupe(out))
}

func readLoadFiles(paths []string, opts Options, rep *report.Report) []string {
	var out []string
	for _, path := range paths {
		result, err := (adapters.PlainTextLineAdapter{}).Read(path)
		if err != nil {
			rep.Fatal = toolkiterrors.New(
				toolkiterrors.ExitInput,
				toolkiterrors.CodeInputNotFound,
				"could not read load file",
				path,
				"Verify the file exists and is readable.",
				err,
			)
			return nil
		}
		for _, entry := range result.Words {
			normalized, ok := words.Normalize(entry.Text)
			if !ok {
				rep.RejectedLines++
				rep.AddWarning("invalid load entry skipped: " + path + ": " + entry.Text)
				continue
			}
			if !withinLengthRange(normalized, opts) {
				rep.RejectedByLength++
				rep.AddWarning("load entry outside --length range skipped: " + path + ": " + entry.Text)
				continue
			}
			out = append(out, normalized)
		}
	}
	return words.Sort(words.Dedupe(out))
}

func normalizeSourceWord(raw string, opts Options, rep *report.Report) (string, bool) {
	normalized, ok := words.Normalize(raw)
	if !ok {
		rep.RejectedLines++
		return "", false
	}
	if !withinLengthRange(normalized, opts) {
		rep.RejectedByLength++
		return "", false
	}
	return normalized, true
}

func withinLengthRange(word string, opts Options) bool {
	length := len([]rune(word))
	if opts.MinLength > 0 && length < opts.MinLength {
		return false
	}
	if opts.MaxLength > 0 && length > opts.MaxLength {
		return false
	}
	return true
}

func deleteWords(merged []string, deleteTerms []string, rep *report.Report) []string {
	if len(deleteTerms) == 0 {
		return merged
	}

	found := make(map[string]bool, len(deleteTerms))
	var out []string
	for _, word := range merged {
		remove := false
		for _, term := range deleteTerms {
			if strings.EqualFold(word, term) {
				found[term] = true
				remove = true
				break
			}
		}
		if !remove {
			out = append(out, word)
		}
	}

	for _, term := range deleteTerms {
		if found[term] {
			rep.DeletedWords = append(rep.DeletedWords, term)
		} else {
			rep.DeleteMissingWords = append(rep.DeleteMissingWords, term)
		}
	}
	return out
}

func addWords(merged []string, addTerms []string, rep *report.Report) []string {
	if len(addTerms) == 0 {
		return merged
	}

	for _, term := range addTerms {
		if containsWord(merged, term) {
			rep.AddAlreadyPresent = append(rep.AddAlreadyPresent, term)
		} else {
			rep.AddedWords = append(rep.AddedWords, term)
		}
	}

	merged = append(merged, addTerms...)
	return merged
}

func containsWord(wordList []string, term string) bool {
	for _, word := range wordList {
		if strings.EqualFold(word, term) {
			return true
		}
	}
	return false
}

// classifyAmbiguous resolves filename-level ambiguity for targets that
// discovery did not already gate by trusted path, downgrading them to
// CandidateUnsafe with a warning rather than allowing a write.
func classifyAmbiguous(targets []target.Target, rep *report.Report) {
	for i := range targets {
		t := &targets[i]
		if t.Kind != target.PositiveDictionary {
			continue
		}

		base := filepath.Base(t.Path)
		reason := classify.ClassifyAmbiguousName(base, classify.PathProvesTrustedDic(t.Path))
		if reason == classify.ReasonNotAmbiguous {
			continue
		}

		t.Kind = target.CandidateUnsafe
		t.Writable = false
		rep.AddWarning("skipped ambiguous candidate: " + t.Path + " (" + string(reason) + ")")
	}
}
