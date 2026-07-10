package discovery

import (
	"path/filepath"

	"github.com/m8urnett/BigDict/internal/target"
)

var vscodeUserDirs = []string{
	filepath.Join("Code", "User"),
	filepath.Join("Code - Insiders", "User"),
	filepath.Join("VSCodium", "User"),
}

// discoverVSCode finds settings.json under known VS Code/VSCodium user
// directories. Whether the cSpell.userWords key actually exists is decided
// later by the adapter at read time, per spec (skip rather than create).
func discoverVSCode(env Env) Result {
	var res Result

	for _, dir := range vscodeUserDirs {
		path := filepath.Join(env.AppData, dir, "settings.json")
		if !fileExists(path) {
			continue
		}
		res.Targets = append(res.Targets, target.Target{
			AppName:    "VS Code",
			Path:       path,
			Kind:       target.PositiveDictionary,
			Format:     target.VSCodeSettingsJson,
			Writable:   true,
			Discovery:  "known VS Code user dir",
			Confidence: target.High,
		})
	}

	return res
}
