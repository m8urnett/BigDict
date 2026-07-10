package discovery

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/m8urnett/BigDict/internal/target"
)

func TestCandidateMatcher(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{"Custom Dictionary.txt", true},
		{"custom dictionary.txt", true}, // case-insensitive
		{"persdict.dat", true},
		{"RoamingCustom.dic", true},
		{"FooCustom.dic", true},
		{"CUSTOM.DIC", true},
		{"default.dic", true},
		{"standard.dic", true},
		{"all.dic", true},
		{"en-US_User.dic", true},
		{"added.txt", true},
		{"added.dic", true},
		{".aspell.en.pws", true},
		{"en.utf-8.add", true},
		{"settings.json", true},
		{"cspell.json", true},
		{".cspell.json", true},
		{"spelling_custom.txt", false},
		{"global.txt", false},
		{"random.txt", false},
	}
	for _, c := range cases {
		if got := candidateMatcher.MatchString(c.name); got != c.want {
			t.Errorf("candidateMatcher(%q) = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestSkipMatcher(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{"default.exc", true},
		{"default.acl", true},
		{"company.acl", true},
		{"exclusion.dic", true},
		{"prohibit_custom.txt", true},
		{"en_US.multi", true},
		{"foo.multi", true},
		{"wordsEn", true},
		{"wordsEN", true},
		{"en_us", true},
		{"en_US.dic", true},
		{"spellfile", true},
		{"CUSTOM.DIC", false},
	}
	for _, c := range cases {
		if got := skipMatcher.MatchString(c.name); got != c.want {
			t.Errorf("skipMatcher(%q) = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestScanAppDataRootsRejectsUntrustedDic(t *testing.T) {
	dir := t.TempDir()
	appData := filepath.Join(dir, "AppData")
	untrustedDir := filepath.Join(appData, "SomeRandomApp")
	if err := os.MkdirAll(untrustedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// "FooCustom.dic" matches the candidate regex's ".*custom\.dic"
	// alternative, but lives outside any trusted path fragment.
	if err := os.WriteFile(filepath.Join(untrustedDir, "FooCustom.dic"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := scanAppDataRoots(Env{AppData: appData, LocalAppData: filepath.Join(dir, "LocalAppData")})

	if len(res.Targets) != 0 {
		t.Fatalf("got %d targets, want 0 (untrusted .dic path must be skipped)", len(res.Targets))
	}
	if len(res.Warnings) != 1 {
		t.Fatalf("got %d warnings, want 1", len(res.Warnings))
	}
}

func TestScanAppDataRootsAcceptsTrustedDic(t *testing.T) {
	dir := t.TempDir()
	appData := filepath.Join(dir, "AppData")
	trustedDir := filepath.Join(appData, "Microsoft", "UProof")
	if err := os.MkdirAll(trustedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(trustedDir, "CUSTOM.DIC"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := scanAppDataRoots(Env{AppData: appData, LocalAppData: filepath.Join(dir, "LocalAppData")})

	if len(res.Targets) != 1 {
		t.Fatalf("got %d targets, want 1", len(res.Targets))
	}
	if res.Targets[0].Format != target.OfficeDic {
		t.Fatalf("Format = %v, want OfficeDic", res.Targets[0].Format)
	}
}

func TestScanAppDataRootsAcceptsOfficeRoamingCustomDic(t *testing.T) {
	dir := t.TempDir()
	appData := filepath.Join(dir, "AppData")
	trustedDir := filepath.Join(appData, "Microsoft", "Office")
	if err := os.MkdirAll(trustedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(trustedDir, "RoamingCustom.dic"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := scanAppDataRoots(Env{AppData: appData, LocalAppData: filepath.Join(dir, "LocalAppData")})

	if len(res.Targets) != 1 {
		t.Fatalf("got %d targets, want 1", len(res.Targets))
	}
	if res.Targets[0].Format != target.OfficeDic {
		t.Fatalf("Format = %v, want OfficeDic", res.Targets[0].Format)
	}
}

func TestScanAppDataRootsAcceptsOnlyOfficeAllDic(t *testing.T) {
	dir := t.TempDir()
	localAppData := filepath.Join(dir, "LocalAppData")
	trustedDir := filepath.Join(localAppData, "ONLYOFFICE", "DesktopEditors", "data", "dictionaries", "all")
	if err := os.MkdirAll(trustedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(trustedDir, "all.dic"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := scanAppDataRoots(Env{AppData: filepath.Join(dir, "AppData"), LocalAppData: localAppData})

	if len(res.Targets) != 1 {
		t.Fatalf("got %d targets, want 1", len(res.Targets))
	}
	if res.Targets[0].Format != target.OnlyOfficeAllDic {
		t.Fatalf("Format = %v, want OnlyOfficeAllDic", res.Targets[0].Format)
	}
}

func TestScanAppDataRootsAcceptsAdobeAddedFiles(t *testing.T) {
	dir := t.TempDir()
	localAppData := filepath.Join(dir, "LocalAppData")
	trustedDir := filepath.Join(localAppData, "Adobe", "Linguistics", "UserDictionaries", "Adobe Custom Dictionary", "en-US")
	if err := os.MkdirAll(trustedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"added.txt", "added.dic"} {
		if err := os.WriteFile(filepath.Join(trustedDir, name), []byte("a\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	res := scanAppDataRoots(Env{AppData: filepath.Join(dir, "AppData"), LocalAppData: localAppData})

	if len(res.Targets) != 2 {
		t.Fatalf("got %d targets, want 2", len(res.Targets))
	}
	for _, got := range res.Targets {
		if got.Format != target.AdobeAddedTxt {
			t.Fatalf("Format = %v, want AdobeAddedTxt", got.Format)
		}
	}
}

func TestScanAppDataRootsRejectsUntrustedAdobeAddedTxt(t *testing.T) {
	dir := t.TempDir()
	appData := filepath.Join(dir, "AppData")
	untrustedDir := filepath.Join(appData, "SomeRandomApp")
	if err := os.MkdirAll(untrustedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(untrustedDir, "added.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := scanAppDataRoots(Env{AppData: appData, LocalAppData: filepath.Join(dir, "LocalAppData")})

	if len(res.Targets) != 0 {
		t.Fatalf("got %d targets, want 0 (untrusted Adobe path must be skipped)", len(res.Targets))
	}
	if len(res.Warnings) != 1 {
		t.Fatalf("got %d warnings, want 1", len(res.Warnings))
	}
}

func TestScanAppDataRootsSkipsKnownUnsafeNames(t *testing.T) {
	dir := t.TempDir()
	appData := filepath.Join(dir, "AppData")
	if err := os.MkdirAll(appData, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appData, "en_US.multi"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := scanAppDataRoots(Env{AppData: appData, LocalAppData: filepath.Join(dir, "LocalAppData")})

	if len(res.Targets) != 0 {
		t.Fatalf("got %d targets, want 0", len(res.Targets))
	}
	if len(res.Warnings) != 1 {
		t.Fatalf("got %d warnings, want 1", len(res.Warnings))
	}
}
