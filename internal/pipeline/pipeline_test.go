package pipeline

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/m8urnett/BigDict/internal/report"
)

func setupFixtureEnv(t *testing.T) (appData, localAppData, userProfile string) {
	t.Helper()
	dir := t.TempDir()
	appData = filepath.Join(dir, "AppData")
	localAppData = filepath.Join(dir, "LocalAppData")
	userProfile = filepath.Join(dir, "UserProfile")

	spellDir := filepath.Join(appData, "Microsoft", "Spelling", "en-US")
	if err := os.MkdirAll(spellDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(spellDir, "default.dic"), []byte("alpha\nBanana\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(spellDir, "default.exc"), []byte("badword\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("APPDATA", appData)
	t.Setenv("LOCALAPPDATA", localAppData)
	t.Setenv("USERPROFILE", userProfile)

	return appData, localAppData, userProfile
}

func TestPipelineShowDoesNotModifyFiles(t *testing.T) {
	appData, _, _ := setupFixtureEnv(t)
	dicPath := filepath.Join(appData, "Microsoft", "Spelling", "en-US", "default.dic")

	before, err := os.ReadFile(dicPath)
	if err != nil {
		t.Fatal(err)
	}

	rep := Run(Options{List: true})

	after, err := os.ReadFile(dicPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatalf("--show must not modify files: before %q, after %q", before, after)
	}

	if len(rep.Updated) != 1 {
		t.Fatalf("got %d eligible targets, want 1", len(rep.Updated))
	}
	if len(rep.BackupPaths) != 0 {
		t.Fatalf("--show must not create backups, got %v", rep.BackupPaths)
	}
}

func TestPipelineScanAppDataSkipsExclusionDictionary(t *testing.T) {
	setupFixtureEnv(t)

	rep := Run(Options{List: true, ScanAppData: true})

	found := false
	for _, w := range rep.Warnings {
		if strings.Contains(w, "default.exc") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected a warning mentioning default.exc, got: %v", rep.Warnings)
	}
}

func TestPipelineReadsSourceOnlyWindowsDictionary(t *testing.T) {
	appData, _, _ := setupFixtureEnv(t)
	auxPath := filepath.Join(appData, "Microsoft", "Spelling", "en-US", "medical.dic")
	if err := os.WriteFile(auxPath, []byte("zebra\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	rep := Run(Options{List: true})
	if rep.TotalWordsRead != 3 {
		t.Fatalf("TotalWordsRead = %d, want 3 including source-only dictionary", rep.TotalWordsRead)
	}
	for _, item := range rep.Updated {
		if item.Path == auxPath {
			t.Fatal("source-only auxiliary dictionary must not be listed as writable")
		}
	}
}

func TestPipelineVerboseRecordsDictionaryContributions(t *testing.T) {
	appData, _, _ := setupFixtureEnv(t)
	dicPath := filepath.Join(appData, "Microsoft", "Spelling", "en-US", "default.dic")

	rep := Run(Options{List: true, Verbose: true})

	for _, contribution := range rep.Contributions {
		if contribution.Path != dicPath {
			continue
		}
		got := strings.Join(contribution.Words, ",")
		if got != "alpha,Banana" {
			t.Fatalf("contribution words = %q, want alpha,Banana", got)
		}
		return
	}
	t.Fatalf("missing contribution for %s: %#v", dicPath, rep.Contributions)
}

func TestPipelineInsertAndTrimWritesMergedDictionary(t *testing.T) {
	appData, _, _ := setupFixtureEnv(t)
	dicPath := filepath.Join(appData, "Microsoft", "Spelling", "en-US", "default.dic")

	rep := Run(Options{
		InsertTerms: []string{"cherry pie"},
		TrimTerms:   []string{"banana"},
	})

	if rep.Fatal != nil {
		t.Fatalf("unexpected fatal error: %v", rep.Fatal)
	}
	if strings.Join(rep.AddedWords, ",") != "cherry pie" {
		t.Fatalf("AddedWords = %v, want cherry pie", rep.AddedWords)
	}
	if strings.Join(rep.DeletedWords, ",") != "banana" {
		t.Fatalf("DeletedWords = %v, want banana", rep.DeletedWords)
	}

	raw, err := os.ReadFile(dicPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if strings.Contains(text, "Banana") {
		t.Fatalf("deleted word still present: %q", text)
	}
	if !strings.Contains(text, "alpha") || !strings.Contains(text, "cherry pie") {
		t.Fatalf("expected alpha and added phrase, got: %q", text)
	}
}

func TestPipelineLoadFileWritesValidEntries(t *testing.T) {
	appData, _, userProfile := setupFixtureEnv(t)
	dicPath := filepath.Join(appData, "Microsoft", "Spelling", "en-US", "default.dic")
	loadPath := filepath.Join(userProfile, "load-words.txt")
	if err := os.MkdirAll(filepath.Dir(loadPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(loadPath, []byte("delta\nbad/path\nmulti word\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	rep := Run(Options{LoadFiles: []string{loadPath}})

	if rep.Fatal != nil {
		t.Fatalf("unexpected fatal error: %v", rep.Fatal)
	}
	if rep.RejectedLines != 1 {
		t.Fatalf("RejectedLines = %d, want 1", rep.RejectedLines)
	}
	if strings.Join(rep.AddedWords, ",") != "delta,multi word" {
		t.Fatalf("AddedWords = %v, want delta,multi word", rep.AddedWords)
	}

	raw, err := os.ReadFile(dicPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.Contains(text, "delta") || !strings.Contains(text, "multi word") {
		t.Fatalf("expected loaded words, got: %q", text)
	}
	if strings.Contains(text, "bad/path") {
		t.Fatalf("invalid load entry was written: %q", text)
	}
}

func TestPipelineBaseSeedsMergedDictionary(t *testing.T) {
	appData, _, userProfile := setupFixtureEnv(t)
	dicPath := filepath.Join(appData, "Microsoft", "Spelling", "en-US", "default.dic")
	basePath := filepath.Join(userProfile, "base-words.txt")
	if err := os.MkdirAll(filepath.Dir(basePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(basePath, []byte("baseword\nbad/path\nbanana\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	rep := Run(Options{BasePath: basePath})

	if rep.Fatal != nil {
		t.Fatalf("unexpected fatal error: %v", rep.Fatal)
	}
	if rep.BaseWordsRead != 3 {
		t.Fatalf("BaseWordsRead = %d, want 3", rep.BaseWordsRead)
	}
	if rep.RejectedLines != 1 {
		t.Fatalf("RejectedLines = %d, want 1", rep.RejectedLines)
	}

	raw, err := os.ReadFile(dicPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.Contains(text, "baseword") {
		t.Fatalf("base word not written: %q", text)
	}
	if strings.Contains(text, "bad/path") {
		t.Fatalf("invalid base entry was written: %q", text)
	}
}

func TestPipelineLengthFiltersSourcesAndInsertTerms(t *testing.T) {
	appData, _, _ := setupFixtureEnv(t)
	dicPath := filepath.Join(appData, "Microsoft", "Spelling", "en-US", "default.dic")

	rep := Run(Options{
		MinLength:   6,
		MaxLength:   6,
		InsertTerms: []string{"pear", "papaya"},
	})

	if rep.Fatal != nil {
		t.Fatalf("unexpected fatal error: %v", rep.Fatal)
	}
	if rep.RejectedByLength != 2 {
		t.Fatalf("RejectedByLength = %d, want 2", rep.RejectedByLength)
	}
	if strings.Join(rep.AddedWords, ",") != "papaya" {
		t.Fatalf("AddedWords = %v, want papaya", rep.AddedWords)
	}

	raw, err := os.ReadFile(dicPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, want := range []string{"Banana", "papaya"} {
		if !strings.Contains(text, want) {
			t.Fatalf("expected %q in filtered output: %q", want, text)
		}
	}
	for _, reject := range []string{"alpha", "pear"} {
		if strings.Contains(text, reject) {
			t.Fatalf("length-filtered word %q was written: %q", reject, text)
		}
	}
}

func TestPipelineCleanRewritesCanonicalDictionary(t *testing.T) {
	appData, _, _ := setupFixtureEnv(t)
	dicPath := filepath.Join(appData, "Microsoft", "Spelling", "en-US", "default.dic")
	if err := os.WriteFile(dicPath, []byte(" banana \nalpha\nalpha\nbad/path\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	rep := Run(Options{Clean: true})

	if rep.Fatal != nil {
		t.Fatalf("unexpected fatal error: %v", rep.Fatal)
	}
	if !rep.Clean {
		t.Fatal("expected clean mode to be recorded")
	}
	if rep.RejectedLines != 1 {
		t.Fatalf("RejectedLines = %d, want 1", rep.RejectedLines)
	}

	raw, err := os.ReadFile(dicPath)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(raw), "alpha\nbanana\n"; got != want {
		t.Fatalf("clean output = %q, want %q", got, want)
	}
}

func TestPipelineLoadFileMissingReturnsInputError(t *testing.T) {
	_, _, userProfile := setupFixtureEnv(t)
	missing := filepath.Join(userProfile, "missing.txt")

	rep := Run(Options{LoadFiles: []string{missing}})

	if rep.Fatal == nil {
		t.Fatal("expected fatal error for missing load file")
	}
	if rep.ExitCode() != report.ExitNoUsableTargets {
		t.Fatalf("ExitCode() = %d, want %d", rep.ExitCode(), report.ExitNoUsableTargets)
	}
}

func TestPipelineRealRunWritesWithoutBackupsByDefault(t *testing.T) {
	appData, _, _ := setupFixtureEnv(t)
	dicPath := filepath.Join(appData, "Microsoft", "Spelling", "en-US", "default.dic")

	rep := Run(Options{})

	if rep.Fatal != nil {
		t.Fatalf("unexpected fatal error: %v", rep.Fatal)
	}
	if len(rep.Updated) != 1 {
		t.Fatalf("got %d updated targets, want 1", len(rep.Updated))
	}
	if len(rep.BackupPaths) != 0 {
		t.Fatalf("got backup paths by default: %v", rep.BackupPaths)
	}
	matches, err := filepath.Glob(dicPath + ".bak*")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("default write created backup files: %v", matches)
	}

	raw, err := os.ReadFile(dicPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.Contains(text, "Banana") || !strings.Contains(text, "alpha") {
		t.Fatalf("expected merged words to be written, got: %q", text)
	}

	if rep.ExitCode() != report.ExitSuccess && rep.ExitCode() != report.ExitPartialSuccess {
		t.Fatalf("ExitCode() = %d, want success or partial success", rep.ExitCode())
	}
}

func TestPipelineBackupFlagWritesTimestampedBackup(t *testing.T) {
	setupFixtureEnv(t)

	rep := Run(Options{Backup: true})

	if rep.Fatal != nil {
		t.Fatalf("unexpected fatal error: %v", rep.Fatal)
	}
	if len(rep.BackupPaths) != 1 {
		t.Fatalf("got %d backup paths, want 1", len(rep.BackupPaths))
	}
	if _, err := os.Stat(rep.BackupPaths[0]); err != nil {
		t.Fatalf("backup file missing: %v", err)
	}
	if !strings.Contains(rep.BackupPaths[0], ".bak-") {
		t.Fatalf("backup path = %q, want timestamped .bak- path", rep.BackupPaths[0])
	}
}

func TestPipelineSkipsUnrecognizedFormatWithoutTouchingFile(t *testing.T) {
	appData, _, _ := setupFixtureEnv(t)

	wordbookDir := filepath.Join(appData, "LibreOffice", "4", "user", "wordbook")
	if err := os.MkdirAll(wordbookDir, 0o755); err != nil {
		t.Fatal(err)
	}
	standardPath := filepath.Join(wordbookDir, "standard.dic")
	original := "not a recognized header\ncherry\n"
	if err := os.WriteFile(standardPath, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	rep := Run(Options{List: false})

	if rep.Fatal != nil {
		t.Fatalf("unexpected fatal error: %v", rep.Fatal)
	}

	raw, err := os.ReadFile(standardPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != original {
		t.Fatalf("file with unrecognized header must be left untouched, got: %q", string(raw))
	}

	found := false
	for _, w := range rep.Warnings {
		if strings.Contains(w, "standard.dic") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected a warning about standard.dic, got: %v", rep.Warnings)
	}
}

func TestPipelineFatalWhenEnvUnresolved(t *testing.T) {
	t.Setenv("APPDATA", "")
	t.Setenv("LOCALAPPDATA", "x")
	t.Setenv("USERPROFILE", "x")

	rep := Run(Options{})

	if rep.Fatal == nil {
		t.Fatal("expected fatal error when APPDATA is unset")
	}
	if rep.ExitCode() != report.ExitInternalError {
		t.Fatalf("ExitCode() = %d, want %d", rep.ExitCode(), report.ExitInternalError)
	}
}
