package discovery

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/m8urnett/BigDict/internal/jsonc"
	"github.com/m8urnett/BigDict/internal/target"
	toolkitpaths "github.com/m8urnett/toolkit/paths"
)

type dictionaryDefinition struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	AddWords bool   `json:"addWords"`
}

type configuredDictionaries struct {
	DictionaryDefinitions       []dictionaryDefinition `json:"dictionaryDefinitions"`
	CSpellDictionaryDefinitions []dictionaryDefinition `json:"cSpell.dictionaryDefinitions"`
	Words                       json.RawMessage        `json:"words"`
	UserWords                   json.RawMessage        `json:"userWords"`
	CSpellUserWords             json.RawMessage        `json:"cSpell.userWords"`
	LTeXDictionary              map[string][]string    `json:"ltex.dictionary"`
}

var cspellEnvPattern = regexp.MustCompile(`\$\{env:([^}]+)\}`)

// expandConfiguredWordLists turns explicit cSpell addWords dictionaries and
// LTeX external dictionary references into independently readable/writable
// targets. Invalid, remote, wildcard, or missing paths are ignored.
func expandConfiguredWordLists(res *Result, env Env) {
	initial := append([]target.Target(nil), res.Targets...)
	res.Targets = res.Targets[:0]
	for _, configTarget := range initial {
		if configTarget.Format != target.CSpellJson && configTarget.Format != target.VSCodeSettingsJson {
			res.Targets = append(res.Targets, configTarget)
			continue
		}
		raw, err := os.ReadFile(configTarget.Path)
		if err != nil {
			// Retain unreadable candidates so the adapter can report the
			// underlying lock or permission problem.
			res.Targets = append(res.Targets, configTarget)
			continue
		}
		var config configuredDictionaries
		if jsonc.Unmarshal(raw, &config) != nil {
			// A known cSpell config should surface malformed JSON. Generic
			// settings.json files need a supported field before they qualify.
			if configTarget.Format == target.CSpellJson {
				res.Targets = append(res.Targets, configTarget)
			}
			continue
		}

		if hasInlineDictionary(configTarget.Format, config) {
			res.Targets = append(res.Targets, configTarget)
		}

		definitions := append(config.DictionaryDefinitions, config.CSpellDictionaryDefinitions...)
		for _, definition := range definitions {
			if !definition.AddWords {
				continue
			}
			path, ok := resolveConfiguredPath(definition.Path, configTarget.Path, env)
			if !ok || !fileExists(path) {
				continue
			}
			name := definition.Name
			if name == "" {
				name = filepath.Base(path)
			}
			res.Targets = append(res.Targets, target.Target{
				AppName:    "cSpell " + name,
				Path:       path,
				Kind:       target.PositiveDictionary,
				Format:     target.CSpellWordList,
				Writable:   true,
				Discovery:  "cSpell dictionaryDefinitions addWords",
				Confidence: target.High,
			})
		}

		for language, entries := range config.LTeXDictionary {
			for _, entry := range entries {
				if !strings.HasPrefix(entry, ":") {
					continue
				}
				path, ok := resolveConfiguredPath(strings.TrimPrefix(entry, ":"), configTarget.Path, env)
				if !ok || !fileExists(path) {
					continue
				}
				res.Targets = append(res.Targets, target.Target{
					AppName:    "LTeX " + language,
					Path:       path,
					Kind:       target.PositiveDictionary,
					Format:     target.PlainWordList,
					Writable:   true,
					Discovery:  "ltex.dictionary external file",
					Confidence: target.High,
				})
			}
		}
	}
}

func hasInlineDictionary(format target.FormatKind, config configuredDictionaries) bool {
	switch format {
	case target.CSpellJson:
		return len(config.Words) > 0 || len(config.UserWords) > 0
	case target.VSCodeSettingsJson:
		return len(config.CSpellUserWords) > 0 || len(config.LTeXDictionary) > 0
	default:
		return false
	}
}

func resolveConfiguredPath(configured, configPath string, env Env) (string, bool) {
	path := strings.TrimSpace(configured)
	if path == "" || strings.Contains(path, "://") || strings.ContainsAny(path, "*?") {
		return "", false
	}
	path = cspellEnvPattern.ReplaceAllStringFunc(path, func(match string) string {
		parts := cspellEnvPattern.FindStringSubmatch(match)
		if len(parts) != 2 {
			return match
		}
		return os.Getenv(parts[1])
	})
	if path == "" || strings.Contains(path, "${") {
		return "", false
	}
	if path == "~" {
		path = env.UserProfile
	} else if strings.HasPrefix(path, `~\`) || strings.HasPrefix(path, "~/") {
		path = filepath.Join(env.UserProfile, path[2:])
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(filepath.Dir(configPath), path)
	}
	normalized, err := toolkitpaths.Normalize(path)
	return normalized, err == nil
}
