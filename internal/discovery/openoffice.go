package discovery

import (
	"path/filepath"

	"github.com/m8urnett/BigDict/internal/target"
)

// discoverOpenOffice finds Apache OpenOffice user wordbooks. They use the
// same OOoUserDict format as LibreOffice, but live in a separate profile.
func discoverOpenOffice(env Env) Result {
	var res Result

	roots := []string{
		filepath.Join(env.AppData, "OpenOffice", "4", "user", "wordbook"),
		filepath.Join(env.AppData, "OpenOffice.org", "3", "user", "wordbook"),
	}
	for _, root := range roots {
		for _, path := range globFiles(filepath.Join(root, "*.dic")) {
			res.Targets = append(res.Targets, target.Target{
				AppName:    "Apache OpenOffice",
				Path:       path,
				Kind:       target.PositiveDictionary,
				Format:     target.LibreOfficeDic,
				Writable:   true,
				Discovery:  "OpenOffice user wordbook",
				Confidence: target.High,
			})
		}
	}

	return res
}
