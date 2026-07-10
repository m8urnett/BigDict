//go:build windows

package discovery

import "golang.org/x/sys/windows/registry"

// officeUProofRegistryKeys are checked across common Office version
// subkeys under HKCU for a "UProof" or similarly named custom dictionary
// path value. Office stores this inconsistently across versions, so we
// probe a small set of plausible locations and treat any miss as
// non-fatal — the deterministic AppData glob fallback always runs too.
var officeUProofRegistryKeys = []struct {
	path  string
	value string
}{
	{`Software\Microsoft\Office\16.0\Common\General`, "CustomDictionaryPath"},
	{`Software\Microsoft\Shared Tools\Proofing Tools\Custom Dictionaries`, "Custom Dictionary"},
}

func realRegistryUProofPaths() []string {
	var out []string
	for _, k := range officeUProofRegistryKeys {
		key, err := registry.OpenKey(registry.CURRENT_USER, k.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		v, _, err := key.GetStringValue(k.value)
		_ = key.Close()
		if err == nil && v != "" {
			out = append(out, v)
		}
	}
	return out
}
