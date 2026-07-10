package discovery

import (
	"path/filepath"

	"github.com/m8urnett/BigDict/internal/target"
)

// discoverCSpell checks user-level config locations only. Project-tree
// scanning remains out of scope.
func discoverCSpell(env Env) Result {
	var res Result
	paths := []string{
		filepath.Join(env.UserProfile, ".cspell.json"),
		filepath.Join(env.UserProfile, "cspell.json"),
		filepath.Join(env.AppData, "cspell", "cspell.json"),
		filepath.Join(env.AppData, "cspell", ".cspell.json"),
	}
	for _, path := range paths {
		if !fileExists(path) {
			continue
		}
		res.Targets = append(res.Targets, target.Target{
			AppName:    "cSpell",
			Path:       path,
			Kind:       target.PositiveDictionary,
			Format:     target.CSpellJson,
			Writable:   true,
			Discovery:  "known user-level cSpell config",
			Confidence: target.High,
		})
	}
	return res
}
