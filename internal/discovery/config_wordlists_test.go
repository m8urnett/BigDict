package discovery

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/m8urnett/BigDict/internal/target"
)

func TestDiscoverSkipsVSCodeSettingsWithoutDictionaryFields(t *testing.T) {
	env, settingsPath := writeVSCodeSettings(t, `{
  "editor.fontSize": 14
}`)

	res := Discover(env, false)

	if targetByPath(res.Targets, settingsPath) != nil {
		t.Fatalf("settings without dictionary fields must not be a target: %s", settingsPath)
	}
}

func TestDiscoverKeepsVSCodeSettingsWithInlineDictionary(t *testing.T) {
	env, settingsPath := writeVSCodeSettings(t, `{
  "cSpell.userWords": []
}`)

	res := Discover(env, false)

	found := targetByPath(res.Targets, settingsPath)
	if found == nil {
		t.Fatalf("settings with cSpell.userWords was not discovered: %s", settingsPath)
	}
	if found.Format != target.VSCodeSettingsJson {
		t.Fatalf("format = %v, want VSCodeSettingsJson", found.Format)
	}
}

func TestDiscoverReferencedCSpellWordListWithoutKeepingSettings(t *testing.T) {
	env, settingsPath := writeVSCodeSettings(t, `{
  "cSpell.dictionaryDefinitions": [
    {
      "name": "personal",
      "path": "./personal.txt",
      "addWords": true
    }
  ]
}`)
	wordListPath := filepath.Join(filepath.Dir(settingsPath), "personal.txt")
	if err := os.WriteFile(wordListPath, []byte("alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := Discover(env, false)

	if targetByPath(res.Targets, settingsPath) != nil {
		t.Fatalf("settings without an inline dictionary must not remain a target: %s", settingsPath)
	}
	found := targetByPath(res.Targets, wordListPath)
	if found == nil {
		t.Fatalf("referenced cSpell wordlist was not discovered: %s", wordListPath)
	}
	if found.Format != target.CSpellWordList {
		t.Fatalf("format = %v, want CSpellWordList", found.Format)
	}
}

func writeVSCodeSettings(t *testing.T, contents string) (Env, string) {
	t.Helper()
	root := t.TempDir()
	env := Env{
		AppData:      filepath.Join(root, "AppData"),
		LocalAppData: filepath.Join(root, "LocalAppData"),
		UserProfile:  filepath.Join(root, "UserProfile"),
	}
	settingsPath := filepath.Join(env.AppData, "Code", "User", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settingsPath, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
	return env, settingsPath
}

func targetByPath(targets []target.Target, path string) *target.Target {
	for index := range targets {
		if targets[index].Path == path {
			return &targets[index]
		}
	}
	return nil
}
