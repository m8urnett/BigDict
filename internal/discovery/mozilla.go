package discovery

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"github.com/m8urnett/BigDict/internal/target"
)

// mozillaProfile is one [ProfileN] section parsed from profiles.ini.
type mozillaProfile struct {
	path       string
	isRelative bool
}

// parseProfilesIni parses a Firefox/Thunderbird profiles.ini file, handling
// both relative (IsRelative=1, Path is relative to the profiles.ini
// directory) and absolute (IsRelative=0) profile paths.
func parseProfilesIni(path string) ([]mozillaProfile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	var profiles []mozillaProfile
	var current *mozillaProfile
	inProfileSection := false

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			if current != nil {
				profiles = append(profiles, *current)
			}
			section := line[1 : len(line)-1]
			if strings.HasPrefix(section, "Profile") {
				inProfileSection = true
				current = &mozillaProfile{isRelative: true}
			} else {
				inProfileSection = false
				current = nil
			}
			continue
		}

		if !inProfileSection || current == nil {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)

		switch key {
		case "Path":
			current.path = value
		case "IsRelative":
			current.isRelative = value == "1"
		}
	}
	if current != nil {
		profiles = append(profiles, *current)
	}

	return profiles, scanner.Err()
}

// resolveProfileDir returns the absolute profile directory for p, given the
// directory containing profiles.ini.
func resolveProfileDir(iniDir string, p mozillaProfile) string {
	if p.isRelative {
		return filepath.Join(iniDir, p.path)
	}
	return p.path
}

func discoverMozillaPersdict(appName, profilesIniPath string) Result {
	var res Result

	profiles, err := parseProfilesIni(profilesIniPath)
	if err != nil {
		return res
	}

	iniDir := filepath.Dir(profilesIniPath)
	for _, p := range profiles {
		dir := resolveProfileDir(iniDir, p)
		path := filepath.Join(dir, "persdict.dat")
		if !fileExists(path) {
			continue
		}
		res.Targets = append(res.Targets, target.Target{
			AppName:    appName,
			Path:       path,
			Kind:       target.PositiveDictionary,
			Format:     target.FirefoxPersdict,
			Writable:   true,
			Discovery:  "profiles.ini",
			Confidence: target.High,
		})
	}

	return res
}

func discoverFirefox(env Env) Result {
	return discoverMozillaPersdict("Firefox", filepath.Join(env.AppData, "Mozilla", "Firefox", "profiles.ini"))
}

func discoverWaterfox(env Env) Result {
	return discoverMozillaPersdict("Waterfox", filepath.Join(env.AppData, "Waterfox", "profiles.ini"))
}

func discoverLibreWolf(env Env) Result {
	for _, root := range []string{"librewolf", "LibreWolf"} {
		path := filepath.Join(env.AppData, root, "profiles.ini")
		if fileExists(path) {
			return discoverMozillaPersdict("LibreWolf", path)
		}
	}
	return Result{}
}

func discoverFloorp(env Env) Result {
	return discoverMozillaPersdict("Floorp", filepath.Join(env.AppData, "Floorp", "profiles.ini"))
}

func discoverPaleMoon(env Env) Result {
	return discoverMozillaPersdict("Pale Moon", filepath.Join(env.AppData, "Moonchild Productions", "Pale Moon", "profiles.ini"))
}

func discoverBasilisk(env Env) Result {
	return discoverMozillaPersdict("Basilisk", filepath.Join(env.AppData, "Moonchild Productions", "Basilisk", "profiles.ini"))
}

func discoverSeaMonkey(env Env) Result {
	return discoverMozillaPersdict("SeaMonkey", filepath.Join(env.AppData, "Mozilla", "SeaMonkey", "profiles.ini"))
}

func discoverZen(env Env) Result {
	for _, root := range []string{"zen", "Zen Browser"} {
		path := filepath.Join(env.AppData, root, "profiles.ini")
		if fileExists(path) {
			return discoverMozillaPersdict("Zen Browser", path)
		}
	}
	return Result{}
}

func discoverThunderbird(env Env) Result {
	return discoverMozillaPersdict("Thunderbird", filepath.Join(env.AppData, "Thunderbird", "profiles.ini"))
}
