package discovery

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseProfilesIniRelativeAndAbsolute(t *testing.T) {
	dir := t.TempDir()
	iniPath := filepath.Join(dir, "profiles.ini")

	ini := `[Profile0]
Name=default-release
IsRelative=1
Path=Profiles/abc123.default-release

[Profile1]
Name=other
IsRelative=0
Path=` + filepath.Join(dir, "absolute-profile") + `

[General]
StartWithLastProfile=1
`
	if err := os.WriteFile(iniPath, []byte(ini), 0o644); err != nil {
		t.Fatal(err)
	}

	profiles, err := parseProfilesIni(iniPath)
	if err != nil {
		t.Fatalf("parseProfilesIni: %v", err)
	}
	if len(profiles) != 2 {
		t.Fatalf("got %d profiles, want 2", len(profiles))
	}

	relDir := resolveProfileDir(dir, profiles[0])
	wantRel := filepath.Join(dir, "Profiles", "abc123.default-release")
	if relDir != wantRel {
		t.Fatalf("relative profile dir = %q, want %q", relDir, wantRel)
	}

	absDir := resolveProfileDir(dir, profiles[1])
	wantAbs := filepath.Join(dir, "absolute-profile")
	if absDir != wantAbs {
		t.Fatalf("absolute profile dir = %q, want %q", absDir, wantAbs)
	}
}

func TestDiscoverMozillaPersdictFindsExistingFiles(t *testing.T) {
	dir := t.TempDir()
	profileDir := filepath.Join(dir, "Profiles", "abc123.default-release")
	if err := os.MkdirAll(profileDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profileDir, "persdict.dat"), []byte("alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	iniPath := filepath.Join(dir, "profiles.ini")
	ini := `[Profile0]
IsRelative=1
Path=Profiles/abc123.default-release
`
	if err := os.WriteFile(iniPath, []byte(ini), 0o644); err != nil {
		t.Fatal(err)
	}

	res := discoverMozillaPersdict("Firefox", iniPath)
	if len(res.Targets) != 1 {
		t.Fatalf("got %d targets, want 1", len(res.Targets))
	}
	if res.Targets[0].AppName != "Firefox" {
		t.Fatalf("AppName = %q, want Firefox", res.Targets[0].AppName)
	}
}
