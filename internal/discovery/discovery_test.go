package discovery

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/m8urnett/BigDict/internal/target"
)

func TestDiscoverClassifiesExclusionDictionaries(t *testing.T) {
	dir := t.TempDir()
	spellDir := filepath.Join(dir, "AppData", "Microsoft", "Spelling", "en-US")
	if err := os.MkdirAll(spellDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(spellDir, "default.dic"), []byte("alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	env := Env{
		AppData:      filepath.Join(dir, "AppData"),
		LocalAppData: filepath.Join(dir, "LocalAppData"),
		UserProfile:  filepath.Join(dir, "UserProfile"),
	}

	res := Discover(env, false)

	var found *target.Target
	for i := range res.Targets {
		if res.Targets[i].Format == target.WindowsDefaultDic {
			found = &res.Targets[i]
		}
	}
	if found == nil {
		t.Fatal("expected to discover the Windows Spelling default.dic target")
	}
	if found.Kind != target.PositiveDictionary {
		t.Fatalf("Kind = %v, want PositiveDictionary", found.Kind)
	}
	if !found.Eligible() {
		t.Fatal("expected target to be eligible for write")
	}
}

func TestResolveEnvFailsCleanlyWhenUnset(t *testing.T) {
	t.Setenv("APPDATA", "")
	t.Setenv("LOCALAPPDATA", "something")
	t.Setenv("USERPROFILE", "something")

	if _, err := ResolveEnv(); err == nil {
		t.Fatal("expected ResolveEnv to fail when APPDATA is unset")
	}
}
