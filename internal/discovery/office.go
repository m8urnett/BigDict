package discovery

import (
	"path/filepath"

	"github.com/m8urnett/BigDict/internal/target"
)

// registryUProofPaths is overridable in tests so Registry access (which
// only works on real Windows) doesn't need to be exercised directly; it
// should return any UProof directory the Registry points at, or nil if
// none is found or Registry access fails.
var registryUProofPaths = realRegistryUProofPaths

// discoverOffice finds Microsoft Office custom dictionaries. Registry
// discovery is attempted first; the deterministic %APPDATA%\Microsoft\UProof
// glob is always also consulted as a fallback so Registry failure never
// blocks discovery entirely.
func discoverOffice(env Env) Result {
	var res Result

	dirs := map[string]bool{
		filepath.Join(env.AppData, "Microsoft", "UProof"): true,
	}
	for _, p := range registryUProofPaths() {
		dirs[p] = true
	}

	for dir := range dirs {
		for _, path := range globFiles(filepath.Join(dir, "*.dic")) {
			res.Targets = append(res.Targets, target.Target{
				AppName:    "Microsoft Office",
				Path:       path,
				Kind:       target.PositiveDictionary,
				Format:     target.OfficeDic,
				Writable:   true,
				Discovery:  "Microsoft\\UProof",
				Confidence: target.High,
			})
		}
	}

	return res
}
