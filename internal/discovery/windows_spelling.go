package discovery

import (
	"path/filepath"
	"strings"

	"github.com/m8urnett/BigDict/internal/target"
)

// discoverWindowsSpelling finds per-language added-word dictionaries under
// %APPDATA%\Microsoft\Spelling\*. default.dic is writable. Additional .dic
// files are recognized by the Windows spelling service but treated as
// source-only because the API itself considers them read-only.
func discoverWindowsSpelling(env Env) Result {
	var res Result

	root := filepath.Join(env.AppData, "Microsoft", "Spelling")
	for _, path := range globFiles(filepath.Join(root, "*", "*.dic")) {
		writable := strings.EqualFold(filepath.Base(path), "default.dic")
		res.Targets = append(res.Targets, target.Target{
			AppName:    "Windows Spelling",
			Path:       path,
			Kind:       target.PositiveDictionary,
			Format:     target.WindowsDefaultDic,
			Writable:   writable,
			Discovery:  "Microsoft\\Spelling",
			Confidence: target.High,
		})
	}

	return res
}
