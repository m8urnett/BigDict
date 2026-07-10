package discovery

import (
	"path/filepath"

	"github.com/m8urnett/BigDict/internal/target"
)

func discoverSublimeText(env Env) Result {
	var res Result

	for _, productDir := range []string{"Sublime Text", "Sublime Text 3"} {
		path := filepath.Join(env.AppData, productDir, "Packages", "User", "Preferences.sublime-settings")
		if !fileExists(path) {
			continue
		}
		res.Targets = append(res.Targets, target.Target{
			AppName:    productDir,
			Path:       path,
			Kind:       target.PositiveDictionary,
			Format:     target.SublimeSettingsJson,
			Writable:   true,
			Discovery:  "Sublime Text user preferences",
			Confidence: target.High,
		})
	}

	return res
}
