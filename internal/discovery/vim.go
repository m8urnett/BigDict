package discovery

import (
	"path/filepath"

	"github.com/m8urnett/BigDict/internal/target"
)

// discoverVim finds Vim/Neovim spell add files (*.utf-8.add) under the
// known spell directories for each editor variant.
func discoverVim(env Env) Result {
	var res Result

	roots := []string{
		filepath.Join(env.UserProfile, "vimfiles", "spell"),
		filepath.Join(env.LocalAppData, "nvim", "spell"),
		filepath.Join(env.AppData, "Vim", "spell"),
	}

	for _, root := range roots {
		for _, path := range globFiles(filepath.Join(root, "*.utf-8.add")) {
			res.Targets = append(res.Targets, target.Target{
				AppName:    "Vim/Neovim",
				Path:       path,
				Kind:       target.PositiveDictionary,
				Format:     target.VimSpellAdd,
				Writable:   true,
				Discovery:  "vim/nvim spell dir",
				Confidence: target.High,
			})
		}
	}

	return res
}
