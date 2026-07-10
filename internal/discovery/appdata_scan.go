package discovery

import (
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/m8urnett/BigDict/internal/classify"
	"github.com/m8urnett/BigDict/internal/target"
)

// candidateMatcher and skipMatcher implement the spec's --deep
// regexes verbatim (case-insensitive, anchored to the basename).
var candidateMatcher = regexp.MustCompile(`(?i)^(` +
	`Custom Dictionary\.txt|` +
	`persdict\.dat|` +
	`roamingcustom\.dic|` +
	`.*custom\.dic|` +
	`CUSTOM\.DIC|` +
	`default\.dic|` +
	`standard\.dic|` +
	`all\.dic|` +
	`en-US_User\.dic|` +
	`added\.txt|` +
	`added\.dic|` +
	`\.aspell\.[^.\\/]+\.pws|` +
	`[a-z]{2}([_-][A-Z]{2})?\.utf-8\.add|` +
	`en\.utf-8\.add|` +
	`settings\.json|` +
	`cspell\.json|` +
	`\.cspell\.json` +
	`)$`)

var skipMatcher = regexp.MustCompile(`(?i)^(` +
	`default\.exc|` +
	`default\.acl|` +
	`.*\.acl|` +
	`exclusion\.dic|` +
	`prohibit_custom\.txt|` +
	`en_US\.multi|` +
	`.*\.multi|` +
	`wordsEn|` +
	`wordsEN|` +
	`en_us|` +
	`en_US\.dic|` +
	`spellfile` +
	`)$`)

// formatForFilename maps a matched candidate basename to the adapter
// format it implies. Bare *.dic names handled by the custom.dic and
// default.dic/standard.dic/CUSTOM.DIC/roamingcustom.dic/en-US_User.dic
// alternatives are mapped individually since they imply different
// adapters depending on which app produces them.
func formatForFilename(name string) target.FormatKind {
	lower := strings.ToLower(name)
	switch {
	case lower == "custom dictionary.txt":
		return target.ChromiumCustomDictionary
	case lower == "persdict.dat":
		return target.FirefoxPersdict
	case lower == "roamingcustom.dic", lower == "custom.dic":
		return target.OfficeDic
	case strings.HasSuffix(lower, "custom.dic"):
		return target.OfficeDic
	case lower == "default.dic":
		return target.WindowsDefaultDic
	case lower == "standard.dic":
		return target.LibreOfficeDic
	case lower == "en-us_user.dic":
		return target.EWSoftwareUserDic
	case lower == "all.dic":
		return target.OnlyOfficeAllDic
	case lower == "added.txt", lower == "added.dic":
		return target.AdobeAddedTxt
	case strings.HasPrefix(lower, ".aspell.") && strings.HasSuffix(lower, ".pws"):
		return target.AspellPersonalDictionary
	case strings.HasSuffix(lower, ".utf-8.add"):
		return target.VimSpellAdd
	case lower == "settings.json":
		return target.VSCodeSettingsJson
	case lower == "cspell.json", lower == ".cspell.json":
		return target.CSpellJson
	default:
		return target.UnknownFormat
	}
}

// scanAppDataRoots recursively walks %APPDATA% and %LOCALAPPDATA%,
// matching candidate filenames case-insensitively per the spec's regexes.
// Bare .dic files are only accepted when the path strongly indicates a
// trusted user/custom dictionary location; otherwise they (and any other
// ambiguous match) are reported as skipped rather than guessed at.
func scanAppDataRoots(env Env) Result {
	var res Result

	for _, root := range []string{env.AppData, env.LocalAppData} {
		walkAppData(root, &res)
	}

	return res
}

func walkAppData(root string, res *Result) {
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // permission errors etc: skip this entry, keep walking
		}
		if d.IsDir() {
			return nil
		}

		name := d.Name()

		if skipMatcher.MatchString(name) {
			res.Warnings = append(res.Warnings, Warning{
				Path:    path,
				Message: "found candidate, skipped unsupported or unsafe name: " + path,
			})
			return nil
		}

		if !candidateMatcher.MatchString(name) {
			return nil
		}

		if strings.EqualFold(name, "added.txt") && !classify.PathProvesTrustedAdobeDictionary(path) {
			res.Warnings = append(res.Warnings, Warning{
				Path:    path,
				Message: "found candidate, skipped untrusted Adobe dictionary location: " + path,
			})
			return nil
		}

		if strings.HasSuffix(strings.ToLower(name), ".dic") &&
			!classify.PathProvesTrustedDic(path) &&
			!classify.PathProvesTrustedAdobeDictionary(path) {
			res.Warnings = append(res.Warnings, Warning{
				Path:    path,
				Message: "found candidate, skipped untrusted .dic location: " + path,
			})
			return nil
		}

		format := formatForFilename(name)
		if format == target.UnknownFormat {
			return nil
		}

		res.Targets = append(res.Targets, target.Target{
			AppName:    "AppData scan",
			Path:       path,
			Kind:       target.PositiveDictionary,
			Format:     format,
			Writable:   true,
			Discovery:  "--deep",
			Confidence: target.Medium,
		})

		return nil
	})
}
