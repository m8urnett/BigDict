# BigDict

A small Windows-first CLI tool that synchronizes user spelling/custom dictionary files across common applications. This means that using "Add to dictionary" can now ensure that words are synced across every application's dictionary.

BigDict discovers known user dictionary files, reads their accepted-word lists, normalizes/dedupes/sorts all words, then writes the merged result back to every supported writable target using that target's native format.

It is designed to be simple, conservative, and safe: writes are atomic, validated by re-reading the file afterward, and can create timestamped backups when `--backup` is set. Ambiguous files and dictionary files in untrusted locations are skipped with a warning rather than guessed at.

Module path: `github.com/m8urnett/BigDict`

## Requirements

- Windows 10 or later for normal use.
- Go 1.26.4 and the sibling `toolkit` checkout for source builds.

The source tree expects `BigDict` and `toolkit` to be adjacent directories because the toolkit module is referenced with `replace github.com/m8urnett/toolkit => ../toolkit`.

## Usage

```sh
bigdict.exe [--deep] [--show] [--backup] [--verbose] [--clean] [--base PATH] [--length RANGE]
bigdict.exe [--deep] [--show] [--backup] [--verbose] [--clean] [--base PATH] [--length RANGE] --insert "word or phrase"
bigdict.exe [--deep] [--show] [--backup] [--verbose] [--clean] [--base PATH] [--length RANGE] --load words.txt
bigdict.exe [--deep] [--show] [--backup] [--verbose] [--clean] [--base PATH] [--length RANGE] --trim "word or phrase"
bigdict.exe [--deep] [--show] [--backup] [--verbose] [--clean] [--base PATH] [--length RANGE] insert "word or phrase"
bigdict.exe [--deep] [--show] [--backup] [--verbose] [--clean] [--base PATH] [--length RANGE] load words.txt
bigdict.exe [--deep] [--show] [--backup] [--verbose] [--clean] [--base PATH] [--length RANGE] trim "word or phrase"
bigdict.exe --version
```

- `--deep` — additionally recursively scans `%APPDATA%` and `%LOCALAPPDATA%` for known dictionary filenames and safe config patterns, beyond the deterministic known paths used by default.
- `--show` — runs discovery, reading, and merging as normal, but does not back up, write, or otherwise modify any file. Lists eligible writable targets.
- `--backup` — creates timestamped `.bak-*` files before replacing writable dictionaries.
- `--verbose` — shows the valid words each readable dictionary contributed.
- `--clean` — performs an explicit clean pass: normalize, dedupe, sort, validate, repair native headers/counts where needed, and rewrite eligible dictionaries.
- `--base` — seeds the merged word list from a line-based base file before discovered dictionaries are folded in.
- `--length` — keeps only entries within a normalized character-length range. Supported forms are `N`, `MIN..MAX`, `MIN..`, and `..MAX`.
- `--insert` — inserts a word or quoted phrase into every eligible writable dictionary; may be repeated.
- `--load` — loads words or phrases from a file, one entry per line; may be repeated.
- `--trim` — removes a word or quoted phrase from every eligible writable dictionary; may be repeated.
- `--version` — prints the BigDict version and exits.

The `insert`, `load`, and `trim` commands are aliases for the matching mutation switches. Global flags must appear before the command name. When insert and trim operations are combined in one run, trims are applied first and insertions second.

### Workflow

1. Discover candidate dictionary files (known paths, app profile discovery, Registry/config discovery, and optionally a deep AppData scan).
2. Classify each candidate by app, format, confidence, and writable safety.
3. Skip unsupported, exclusion, untrusted, or ambiguous candidates (with a warning).
4. Read the base file, if supplied, plus all supported positive dictionary files.
5. Normalize, dedupe, sort, and apply length, trim, load, and insert adjustments.
6. If `--backup` is set, create a timestamped backup for each writable target.
7. Write the merged word list back using each target's native format.
8. Re-read and validate every written file; restore the original file on validation failure.
9. Print a summary, warnings, backup paths when requested, and exit with a status code.

### Supported targets

Microsoft Office custom dictionaries; Windows spelling API dictionaries; Firefox, Waterfox, LibreWolf, Floorp, Pale Moon, Basilisk, SeaMonkey, Zen, and Thunderbird personal dictionaries; Chrome, Edge, Brave, Vivaldi, Opera, Iridium, and other Chromium-family custom dictionaries; Electron-style `Custom Dictionary.txt` files including Notion partitions; LibreOffice and Apache OpenOffice user dictionaries; Sublime Text `added_words`; VS Code cSpell and LTeX settings; `cspell.json`/`.cspell.json` plus `addWords` custom wordlists; Notepad++ DSpellCheck dictionaries; GNU Aspell personal dictionaries; Vim/Neovim spell add files; EWSoftware Visual Studio Spell Checker user dictionaries; ONLYOFFICE Desktop Editors `all.dic`; and path-gated Adobe `added.txt`/`added.dic` dictionaries.

Known unsafe or ambiguous files (e.g. `en_US.multi`, `wordsEN`, `en_us`, unverified `en_US.dic`, `spellfile`), exclusion dictionaries, and Windows AutoCorrect `.acl` files are detected and skipped. AppData `.dic` candidates are writable only when their path proves a known user dictionary location, including Microsoft UProof, Office `RoamingCustom.dic`, Windows Spelling, LibreOffice wordbooks, EWSoftware, Visual Studio Spell Checker, and ONLYOFFICE Desktop Editors `all.dic`. Adobe `added.txt` and `added.dic` candidates are writable only from Adobe Linguistics user dictionary paths. Auxiliary Windows spelling `.dic` files contribute words but remain source-only.

### Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Success — all writable targets updated |
| 1 | Completed with warnings or partial success |
| 2 | Invalid command-line usage |
| 3 | No usable targets found |
| 5 | Write failed for all writable targets |
| 8 | Internal error |
| 9 | Parse failed for all targets |

## Installation and build

```sh
make build
```

Copy `bigdict.exe` to a directory on `PATH`, or run it from the build directory.

## Common usage

```sh
make run
bigdict.exe --show
bigdict.exe --deep --show
bigdict.exe --verbose --show
bigdict.exe --backup
bigdict.exe --clean --length 2..64
bigdict.exe --base master-words.txt
bigdict.exe --trim "word or phrase you don't want"
bigdict.exe insert "new word"
bigdict.exe load words-to-add.txt
```

By default BigDict updates eligible dictionaries without creating persistent backup files. Use `--backup` when you want timestamped `.bak-*` files, and use `--show` to inspect eligible targets without modifying files. `--deep` is off by default because recursive profile scanning reaches farther and takes longer than deterministic discovery.

`--clean` makes the normalization pass explicit. It is useful when the list needs to be straightened out without inserting or trimming requested entries. `--length` adds a firm boundary to the pass, which helps reject accidental stubs and overextended lines before they are written back.

## Development

```sh
make check   # fmt + vet + lint + test
```

## Security and limitations

BigDict works only on local files. It has no telemetry, analytics, cloud sync, network calls, automatic update checks, or crash reporting.

BigDict only writes positively identified user dictionaries. It does not edit system Hunspell dictionaries, exclusion dictionaries, application binaries, or `.dic` files found in untrusted locations. Close applications holding dictionary files open before running a write.

## Troubleshooting

- Use `bigdict.exe --show` to confirm discovery without changing files.
- If a target is reported as locked, close its application and rerun BigDict.
- If no targets are found, verify `%APPDATA%`, `%LOCALAPPDATA%`, and `%USERPROFILE%`; optionally add `--deep`.
- Run with `--backup` to create and report timestamped backup paths. A failed post-write validation is restored automatically during the run.

## License

BSD 3-Clause License. See [LICENSE](LICENSE). Copyright Mark Burnett.
