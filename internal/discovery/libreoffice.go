package discovery

import (
	"path/filepath"

	"github.com/m8urnett/BigDict/internal/target"
)

// discoverLibreOffice finds user wordbook .dic files (e.g. standard.dic)
// under the LibreOffice 4 user profile path. This is the only path treated
// as safe for LibreOffice dictionaries.
func discoverLibreOffice(env Env) Result {
	var res Result

	root := filepath.Join(env.AppData, "LibreOffice", "4", "user", "wordbook")
	for _, path := range globFiles(filepath.Join(root, "*.dic")) {
		res.Targets = append(res.Targets, target.Target{
			AppName:    "LibreOffice",
			Path:       path,
			Kind:       target.PositiveDictionary,
			Format:     target.LibreOfficeDic,
			Writable:   true,
			Discovery:  "LibreOffice\\4\\user\\wordbook",
			Confidence: target.High,
		})
	}

	return res
}
