# Changelog

All notable changes to BigDict are documented in this file.

## Unreleased

### Added

- Support for additional Gecko and Chromium browsers, Notion, Apache OpenOffice, Sublime Text, LTeX external dictionaries, Notepad++ DSpellCheck, and cSpell custom wordlists.
- Source-only discovery for auxiliary Windows spelling dictionaries.
- `--show` mode for non-modifying target discovery and merge previews.
- Deterministic discovery for ONLYOFFICE Desktop Editors `all.dic` and Adobe Creative Cloud `added.txt`/`added.dic` dictionaries.
- `--verbose` mode to show the valid words contributed by each readable dictionary.
- Word and phrase mutation support through `--insert`, `--load`, `--trim`, and matching `insert`, `load`, and `trim` commands.
- `--backup` mode to create timestamped `.bak-*` files before replacing dictionaries.
- `--base` support for seeding the merge from a line-based base word list.
- `--length` filtering for normalized character-length ranges.
- `--clean` mode to make canonical cleanup rewrites explicit.

### Fixed

- Ignore VS Code and VSCodium settings files that do not contain supported dictionary fields instead of reporting false-positive warnings.
- Trust Office `RoamingCustom.dic` under the Microsoft Office roaming profile path during AppData scans, and match trusted `.dic` paths case-insensitively.

### Security

- Dictionary updates use atomic replacement, with persistent backups available through `--backup`.
- Post-write validation restores the original dictionary if the generated file cannot be read back safely.

## 0.1.0 - 2026-06-20

### Added

- Initial BigDict command scaffold and core dictionary synchronization pipeline.
