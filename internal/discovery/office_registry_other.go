//go:build !windows

package discovery

// realRegistryUProofPaths is a no-op on non-Windows platforms; Office
// Registry discovery is Windows-only, and the deterministic AppData glob
// fallback in discoverOffice covers this case.
func realRegistryUProofPaths() []string {
	return nil
}
