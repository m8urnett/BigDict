package discovery

import (
	"path/filepath"

	"github.com/m8urnett/BigDict/internal/target"
)

// discoverOnlyOffice finds ONLYOFFICE Desktop Editors' per-user all.dic file.
func discoverOnlyOffice(env Env) Result {
	var res Result

	path := filepath.Join(env.LocalAppData, "ONLYOFFICE", "DesktopEditors", "data", "dictionaries", "all", "all.dic")
	if fileExists(path) {
		res.Targets = append(res.Targets, target.Target{
			AppName:    "ONLYOFFICE Desktop Editors",
			Path:       path,
			Kind:       target.PositiveDictionary,
			Format:     target.OnlyOfficeAllDic,
			Writable:   true,
			Discovery:  "ONLYOFFICE DesktopEditors",
			Confidence: target.High,
		})
	}

	return res
}
