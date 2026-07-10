package discovery

import (
	"path/filepath"

	"github.com/m8urnett/BigDict/internal/target"
)

// chromiumBrowser describes one Chromium-family browser's user-data root.
type chromiumBrowser struct {
	appName string
	root    func(Env) string
}

var chromiumBrowsers = []chromiumBrowser{
	{"Chrome", func(e Env) string { return filepath.Join(e.LocalAppData, "Google", "Chrome", "User Data") }},
	{"Edge", func(e Env) string { return filepath.Join(e.LocalAppData, "Microsoft", "Edge", "User Data") }},
	{"Brave", func(e Env) string {
		return filepath.Join(e.LocalAppData, "BraveSoftware", "Brave-Browser", "User Data")
	}},
	{"Vivaldi", func(e Env) string { return filepath.Join(e.LocalAppData, "Vivaldi", "User Data") }},
	{"Opera", func(e Env) string { return filepath.Join(e.AppData, "Opera Software") }},
	{"Iridium", func(e Env) string { return filepath.Join(e.LocalAppData, "Iridium", "User Data") }},
	{"Chromium", func(e Env) string { return filepath.Join(e.LocalAppData, "Chromium", "User Data") }},
	{"Thorium", func(e Env) string { return filepath.Join(e.LocalAppData, "Thorium", "User Data") }},
	{"Yandex Browser", func(e Env) string {
		return filepath.Join(e.LocalAppData, "Yandex", "YandexBrowser", "User Data")
	}},
	{"Comodo Dragon", func(e Env) string {
		return filepath.Join(e.LocalAppData, "Comodo", "Dragon", "User Data")
	}},
	{"Avast Secure Browser", func(e Env) string {
		return filepath.Join(e.LocalAppData, "AVAST Software", "Browser", "User Data")
	}},
	{"AVG Secure Browser", func(e Env) string {
		return filepath.Join(e.LocalAppData, "AVG", "Browser", "User Data")
	}},
}

// discoverChromium finds "Custom Dictionary.txt" under each Chromium
// browser's normal-looking user profile directories.
func discoverChromium(env Env) Result {
	var res Result

	for _, b := range chromiumBrowsers {
		root := b.root(env)
		for _, path := range globFiles(filepath.Join(root, "*", "Custom Dictionary.txt")) {
			res.Targets = append(res.Targets, target.Target{
				AppName:    b.appName,
				Path:       path,
				Kind:       target.PositiveDictionary,
				Format:     target.ChromiumCustomDictionary,
				Writable:   true,
				Discovery:  b.appName + " user data",
				Confidence: target.High,
			})
		}
	}

	return res
}
