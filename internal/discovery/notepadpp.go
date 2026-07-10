package discovery

import (
	"path/filepath"

	"github.com/m8urnett/BigDict/internal/target"
)

// discoverNotepadPP finds DSpellCheck's unified UserDic.dic and per-language
// *.usr dictionaries. Installed Hunspell language dictionaries (*.dic/*.aff)
// are deliberately not matched.
func discoverNotepadPP(env Env) Result {
	var res Result

	root := filepath.Join(env.AppData, "Notepad++", "plugins", "Config", "Hunspell")
	var paths []string
	paths = append(paths, globFiles(filepath.Join(root, "UserDic.dic"))...)
	paths = append(paths, globFiles(filepath.Join(root, "*.usr"))...)

	for _, path := range paths {
		res.Targets = append(res.Targets, target.Target{
			AppName:    "Notepad++ DSpellCheck",
			Path:       path,
			Kind:       target.PositiveDictionary,
			Format:     target.NotepadPPUserDic,
			Writable:   true,
			Discovery:  "DSpellCheck current-user Hunspell directory",
			Confidence: target.High,
		})
	}

	return res
}
