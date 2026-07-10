package discovery

import (
	"os"
	"strings"

	"github.com/m8urnett/BigDict/internal/classify"
	"github.com/m8urnett/BigDict/internal/target"
	toolkitpaths "github.com/m8urnett/toolkit/paths"
)

// Warning is a discovery-time, non-fatal note (e.g. a skipped ambiguous
// candidate) to surface in the final report.
type Warning struct {
	Path    string
	Message string
}

// Result is the aggregate output of Discover.
type Result struct {
	Targets  []target.Target
	Warnings []Warning
}

// Discover runs every known discoverer and, if scanAppData is true, also
// recursively scans %APPDATA%/%LOCALAPPDATA% for known candidate filenames.
func Discover(env Env, scanAppData bool) Result {
	var res Result

	discoverers := []func(Env) Result{
		discoverOffice,
		discoverWindowsSpelling,
		discoverFirefox,
		discoverThunderbird,
		discoverWaterfox,
		discoverLibreWolf,
		discoverFloorp,
		discoverPaleMoon,
		discoverBasilisk,
		discoverSeaMonkey,
		discoverZen,
		discoverChromium,
		discoverElectron,
		discoverLibreOffice,
		discoverOpenOffice,
		discoverVSCode,
		discoverSublimeText,
		discoverCSpell,
		discoverNotepadPP,
		discoverAspell,
		discoverVim,
		discoverEWSoftware,
		discoverOnlyOffice,
		discoverAdobe,
	}

	for _, d := range discoverers {
		r := d(env)
		res.Targets = append(res.Targets, r.Targets...)
		res.Warnings = append(res.Warnings, r.Warnings...)
	}

	if scanAppData {
		r := scanAppDataRoots(env)
		res.Targets = append(res.Targets, r.Targets...)
		res.Warnings = append(res.Warnings, r.Warnings...)
	}

	expandConfiguredWordLists(&res, env)
	dedupeTargets(&res)
	applyClassification(&res)

	return res
}

func dedupeTargets(res *Result) {
	seen := make(map[string]int)
	out := make([]target.Target, 0, len(res.Targets))
	for _, candidate := range res.Targets {
		normalized, err := toolkitpaths.Normalize(candidate.Path)
		if err != nil {
			res.Warnings = append(res.Warnings, Warning{
				Path:    candidate.Path,
				Message: "could not normalize discovered path: " + err.Error(),
			})
			continue
		}
		candidate.Path = normalized
		key := strings.ToLower(normalized)
		if idx, ok := seen[key]; ok {
			if candidate.Confidence > out[idx].Confidence {
				out[idx] = candidate
			}
			continue
		}
		seen[key] = len(out)
		out = append(out, candidate)
	}
	res.Targets = out
}

// applyClassification resolves exclusion-dictionary detection across all
// discovered targets, regardless of which discoverer found them.
func applyClassification(res *Result) {
	for i := range res.Targets {
		t := &res.Targets[i]
		if classify.IsExclusionDictionary(t.Path) {
			t.Kind = target.ExclusionDictionary
			t.Writable = false
			res.Warnings = append(res.Warnings, Warning{
				Path:    t.Path,
				Message: "skipped exclusion dictionary: " + t.Path,
			})
		}
	}
}

// globFiles returns existing files matching pattern, silently ignoring
// glob errors (a malformed pattern is a programmer error, not a runtime
// condition we need to surface to the user).
func globFiles(pattern string) []string {
	matches, err := toolkitpaths.Expand(pattern)
	if err != nil {
		return nil
	}
	var out []string
	for _, m := range matches {
		if info, err := os.Stat(m); err == nil && !info.IsDir() {
			out = append(out, m)
		}
	}
	return out
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
