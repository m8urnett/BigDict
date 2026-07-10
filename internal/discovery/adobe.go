package discovery

import (
	"path/filepath"

	"github.com/m8urnett/BigDict/internal/target"
)

// discoverAdobe finds Adobe Creative Cloud user dictionaries under the
// documented per-user Linguistics directory.
func discoverAdobe(env Env) Result {
	var res Result

	root := filepath.Join(env.LocalAppData, "Adobe", "Linguistics", "UserDictionaries", "Adobe Custom Dictionary")
	for _, name := range []string{"added.txt", "added.dic"} {
		for _, path := range globFiles(filepath.Join(root, "*", name)) {
			res.Targets = append(res.Targets, target.Target{
				AppName:    "Adobe Creative Cloud",
				Path:       path,
				Kind:       target.PositiveDictionary,
				Format:     target.AdobeAddedTxt,
				Writable:   true,
				Discovery:  "Adobe Linguistics\\UserDictionaries",
				Confidence: target.High,
			})
		}
	}

	return res
}
