package discovery

import (
	"path/filepath"

	"github.com/m8urnett/BigDict/internal/target"
)

// electronAppRoots are known Electron app config roots searched for a
// "Custom Dictionary.txt" file in the absence of --deep.
var electronAppRoots = []string{
	"Slack",
	"Obsidian",
	"Joplin",
	"Logseq",
	"Evernote",
	"Notion",
}

// discoverElectron finds Slack/Electron-style "Custom Dictionary.txt"
// files under known app config roots only.
func discoverElectron(env Env) Result {
	var res Result

	for _, app := range electronAppRoots {
		path := filepath.Join(env.AppData, app, "Custom Dictionary.txt")
		paths := []string{path}
		if app == "Notion" {
			paths = append(paths, globFiles(filepath.Join(env.AppData, app, "Partitions", "*", "Custom Dictionary.txt"))...)
		}
		for _, candidate := range paths {
			if !fileExists(candidate) {
				continue
			}
			res.Targets = append(res.Targets, target.Target{
				AppName:    app,
				Path:       candidate,
				Kind:       target.PositiveDictionary,
				Format:     target.ChromiumCustomDictionary,
				Writable:   true,
				Discovery:  "known Electron app root",
				Confidence: target.High,
			})
		}
	}

	return res
}
