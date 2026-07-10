// Package discovery locates candidate dictionary files on disk using known
// deterministic paths, app profile discovery, and (optionally) a recursive
// AppData scan.
package discovery

import (
	"fmt"
	"os"
)

// Env holds the resolved required environment variables.
type Env struct {
	AppData      string
	LocalAppData string
	UserProfile  string
}

// ResolveEnv reads APPDATA, LOCALAPPDATA, and USERPROFILE. It returns an
// error if any of them is unset or empty, per spec: discovery must fail
// cleanly rather than guess at hardcoded user paths.
func ResolveEnv() (Env, error) {
	get := func(name string) (string, error) {
		v := os.Getenv(name)
		if v == "" {
			return "", fmt.Errorf("required environment variable %s is not set", name)
		}
		return v, nil
	}

	appData, err := get("APPDATA")
	if err != nil {
		return Env{}, err
	}
	localAppData, err := get("LOCALAPPDATA")
	if err != nil {
		return Env{}, err
	}
	userProfile, err := get("USERPROFILE")
	if err != nil {
		return Env{}, err
	}

	return Env{AppData: appData, LocalAppData: localAppData, UserProfile: userProfile}, nil
}
