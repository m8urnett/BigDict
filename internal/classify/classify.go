// Package classify resolves filename-level ambiguity for dictionary-looking
// files that must not be written by filename alone, and detects exclusion
// dictionaries that must be skipped rather than merged.
package classify

import (
	"path/filepath"
	"strings"
)

// exclusionNames are dictionaries that must be detected, skipped, and
// warned about — never read or written.
var exclusionNames = map[string]bool{
	"default.exc":         true,
	"exclusion.dic":       true,
	"prohibit_custom.txt": true,
}

// IsExclusionDictionary reports whether the file at path is a known
// exclusion dictionary by filename.
func IsExclusionDictionary(path string) bool {
	return exclusionNames[strings.ToLower(filepath.Base(path))]
}

// AmbiguityReason explains why a candidate was classified unsafe by
// filename alone.
type AmbiguityReason string

const (
	ReasonNotAmbiguous  AmbiguityReason = ""
	ReasonAspellMulti   AmbiguityReason = "Aspell dictionary composition file, not a personal word list"
	ReasonCSpellBuiltin AmbiguityReason = "usually a cSpell built-in/default dictionary name"
	ReasonAmbiguousName AmbiguityReason = "too ambiguous: could be a language code, folder, base dictionary, or config key"
	ReasonSystemDic     AmbiguityReason = "usually a Hunspell/system language dictionary"
	ReasonNotAFilename  AmbiguityReason = "usually a Vim/Neovim option name, not a filename"
)

// trustedDicPathFragments are path substrings that, when present, prove a
// bare .dic file is a genuine user/custom dictionary rather than a system
// or language dictionary.
var trustedDicPathFragments = []string{
	`microsoft\uproof`,
	`microsoft\office\roamingcustom.dic`,
	`microsoft\spelling`,
	`libreoffice\4\user\wordbook`,
	`ewsoftware`,
	`visual studio spell checker`,
	`onlyoffice\desktopeditors\data\dictionaries\all\all.dic`,
}

func normalizeCandidatePath(path string) string {
	return strings.ToLower(strings.ReplaceAll(path, "/", `\`))
}

func normalizedBase(path string) string {
	index := strings.LastIndex(path, `\`)
	if index < 0 {
		return path
	}
	return path[index+1:]
}

// PathProvesTrustedDic reports whether path contains one of the known
// trusted directory fragments for bare .dic files.
func PathProvesTrustedDic(path string) bool {
	normalized := normalizeCandidatePath(path)
	for _, frag := range trustedDicPathFragments {
		if strings.Contains(normalized, frag) {
			return true
		}
	}
	return false
}

// PathProvesTrustedAdobeDictionary reports whether path is an Adobe
// Linguistics per-user dictionary file.
func PathProvesTrustedAdobeDictionary(path string) bool {
	normalized := normalizeCandidatePath(path)
	switch normalizedBase(normalized) {
	case "added.txt", "added.dic":
	default:
		return false
	}
	return strings.Contains(normalized, `adobe\linguistics\userdictionaries\adobe custom dictionary\`)
}

// ClassifyAmbiguousName checks the known unsafe/ambiguous filenames called
// out by the spec. trustedPath should be the result of
// PathProvesTrustedDic(path) for .dic files. It returns ReasonNotAmbiguous
// if name isn't one of the recognized ambiguous names.
func ClassifyAmbiguousName(filename string, trustedPath bool) AmbiguityReason {
	lower := strings.ToLower(filename)

	switch {
	case lower == "en_us.multi" || strings.HasSuffix(lower, ".multi"):
		return ReasonAspellMulti
	case lower == "wordsen":
		return ReasonCSpellBuiltin
	case lower == "en_us":
		return ReasonAmbiguousName
	case lower == "en_us.dic":
		if trustedPath {
			return ReasonNotAmbiguous
		}
		return ReasonSystemDic
	case lower == "spellfile":
		return ReasonNotAFilename
	default:
		return ReasonNotAmbiguous
	}
}
