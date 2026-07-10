package discovery

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/m8urnett/BigDict/internal/target"
)

func writeFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func findTarget(res Result, appName string, format target.FormatKind) *target.Target {
	for i := range res.Targets {
		if res.Targets[i].AppName == appName && res.Targets[i].Format == format {
			return &res.Targets[i]
		}
	}
	return nil
}

func findTargetPath(res Result, path string) *target.Target {
	for i := range res.Targets {
		if res.Targets[i].Path == path {
			return &res.Targets[i]
		}
	}
	return nil
}

func TestExpandedKnownApplicationDiscovery(t *testing.T) {
	dir := t.TempDir()
	env := Env{
		AppData:      filepath.Join(dir, "AppData"),
		LocalAppData: filepath.Join(dir, "LocalAppData"),
		UserProfile:  filepath.Join(dir, "User"),
	}

	writeFixture(t, filepath.Join(env.AppData, "OpenOffice", "4", "user", "wordbook", "standard.dic"),
		"OOoUserDict1\nlang: <none>\ntype: positive\nalpha\n")
	writeFixture(t, filepath.Join(env.AppData, "Sublime Text", "Packages", "User", "Preferences.sublime-settings"),
		`{"added_words":["alpha"]}`)
	writeFixture(t, filepath.Join(env.AppData, "Notepad++", "plugins", "Config", "Hunspell", "UserDic.dic"),
		"1\nalpha\n")
	writeFixture(t, filepath.Join(env.AppData, "Notion", "Partitions", "notion", "Custom Dictionary.txt"),
		"alpha\n")
	writeFixture(t, filepath.Join(env.LocalAppData, "BraveSoftware", "Brave-Browser", "User Data", "Default", "Custom Dictionary.txt"),
		"alpha\n")
	writeFixture(t, filepath.Join(env.AppData, "Opera Software", "Opera Stable", "Custom Dictionary.txt"),
		"alpha\n")
	writeFixture(t, filepath.Join(env.LocalAppData, "Iridium", "User Data", "Default", "Custom Dictionary.txt"),
		"alpha\n")
	onlyOfficePath := filepath.Join(env.LocalAppData, "ONLYOFFICE", "DesktopEditors", "data", "dictionaries", "all", "all.dic")
	writeFixture(t, onlyOfficePath, "alpha\n")
	adobeTxtPath := filepath.Join(env.LocalAppData, "Adobe", "Linguistics", "UserDictionaries", "Adobe Custom Dictionary", "en-US", "added.txt")
	writeFixture(t, adobeTxtPath, "alpha\n")
	adobeDicPath := filepath.Join(env.LocalAppData, "Adobe", "Linguistics", "UserDictionaries", "Adobe Custom Dictionary", "en-US", "added.dic")
	writeFixture(t, adobeDicPath, "beta\n")

	res := Discover(env, false)
	cases := []struct {
		app    string
		format target.FormatKind
	}{
		{"Apache OpenOffice", target.LibreOfficeDic},
		{"Sublime Text", target.SublimeSettingsJson},
		{"Notepad++ DSpellCheck", target.NotepadPPUserDic},
		{"Notion", target.ChromiumCustomDictionary},
		{"Brave", target.ChromiumCustomDictionary},
		{"Opera", target.ChromiumCustomDictionary},
		{"Iridium", target.ChromiumCustomDictionary},
		{"ONLYOFFICE Desktop Editors", target.OnlyOfficeAllDic},
		{"Adobe Creative Cloud", target.AdobeAddedTxt},
	}
	for _, tc := range cases {
		if findTarget(res, tc.app, tc.format) == nil {
			t.Errorf("missing %s target with format %v", tc.app, tc.format)
		}
	}
	for _, path := range []string{onlyOfficePath, adobeTxtPath, adobeDicPath} {
		if findTargetPath(res, path) == nil {
			t.Errorf("missing target path %s", path)
		}
	}
}

func TestConfiguredWordListDiscovery(t *testing.T) {
	dir := t.TempDir()
	env := Env{
		AppData:      filepath.Join(dir, "AppData"),
		LocalAppData: filepath.Join(dir, "LocalAppData"),
		UserProfile:  filepath.Join(dir, "User"),
	}
	wordList := filepath.Join(env.UserProfile, "custom-words.txt")
	writeFixture(t, wordList, "alpha\n")
	config := filepath.Join(env.UserProfile, ".cspell.json")
	writeFixture(t, config, `{
  // JSONC is accepted
  "dictionaryDefinitions": [
    {"name":"personal","path":"./custom-words.txt","addWords":true},
  ]
}`)

	res := Discover(env, false)
	found := findTarget(res, "cSpell personal", target.CSpellWordList)
	if found == nil {
		t.Fatal("expected cSpell addWords wordlist target")
	}
	if found.Path != wordList || !found.Eligible() {
		t.Fatalf("unexpected cSpell wordlist target: %#v", found)
	}
}

func TestWindowsAuxiliaryDicIsReadableSourceOnly(t *testing.T) {
	dir := t.TempDir()
	env := Env{
		AppData:      filepath.Join(dir, "AppData"),
		LocalAppData: filepath.Join(dir, "LocalAppData"),
		UserProfile:  filepath.Join(dir, "User"),
	}
	writeFixture(t, filepath.Join(env.AppData, "Microsoft", "Spelling", "en-US", "default.dic"), "alpha\n")
	auxPath := filepath.Join(env.AppData, "Microsoft", "Spelling", "en-US", "medical.dic")
	writeFixture(t, auxPath, "beta\n")

	res := Discover(env, false)
	for _, candidate := range res.Targets {
		if candidate.Path != auxPath {
			continue
		}
		if !candidate.Readable() || candidate.Eligible() || candidate.Writable {
			t.Fatalf("auxiliary Windows dictionary should be readable source-only: %#v", candidate)
		}
		return
	}
	t.Fatal("missing auxiliary Windows dictionary")
}

func TestWaterfoxAndLibreWolfProfiles(t *testing.T) {
	dir := t.TempDir()
	env := Env{
		AppData:      filepath.Join(dir, "AppData"),
		LocalAppData: filepath.Join(dir, "LocalAppData"),
		UserProfile:  filepath.Join(dir, "User"),
	}
	for _, browser := range []string{"Waterfox", "librewolf"} {
		root := filepath.Join(env.AppData, browser)
		writeFixture(t, filepath.Join(root, "profiles.ini"), "[Profile0]\nIsRelative=1\nPath=Profiles/default\n")
		writeFixture(t, filepath.Join(root, "Profiles", "default", "persdict.dat"), "alpha\n")
	}
	res := Discover(env, false)
	if findTarget(res, "Waterfox", target.FirefoxPersdict) == nil {
		t.Fatal("missing Waterfox target")
	}
	if findTarget(res, "LibreWolf", target.FirefoxPersdict) == nil {
		t.Fatal("missing LibreWolf target")
	}
}
