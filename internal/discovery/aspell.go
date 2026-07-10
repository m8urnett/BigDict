package discovery

import (
	"path/filepath"
	"strings"

	"github.com/m8urnett/BigDict/internal/target"
)

// discoverAspell finds GNU Aspell personal dictionaries (.aspell.*.pws)
// under %USERPROFILE%, explicitly skipping .multi composition files.
func discoverAspell(env Env) Result {
	var res Result

	for _, path := range globFiles(filepath.Join(env.UserProfile, ".aspell.*.pws")) {
		if strings.Contains(strings.ToLower(filepath.Base(path)), ".multi") {
			res.Warnings = append(res.Warnings, Warning{
				Path:    path,
				Message: "skipped Aspell composition file: " + path,
			})
			continue
		}
		res.Targets = append(res.Targets, target.Target{
			AppName:    "Aspell",
			Path:       path,
			Kind:       target.PositiveDictionary,
			Format:     target.AspellPersonalDictionary,
			Writable:   true,
			Discovery:  "%USERPROFILE%\\.aspell.*.pws",
			Confidence: target.High,
		})
	}

	return res
}
