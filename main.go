// Command bigdict discovers, merges, and synchronizes user spelling/custom
// dictionary files across common Windows applications.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/m8urnett/BigDict/internal/pipeline"
	toolkitcli "github.com/m8urnett/toolkit/cli"
	toolkiterrors "github.com/m8urnett/toolkit/errors"
)

const version = "0.12.0"

type repeatedStrings []string

func (r *repeatedStrings) String() string {
	return strings.Join(*r, ", ")
}

func (r *repeatedStrings) Set(value string) error {
	*r = append(*r, value)
	return nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("bigdict", flag.ContinueOnError)
	flags.SetOutput(stderr)
	deep := flags.Bool("deep", false, "recursively scan %APPDATA% and %LOCALAPPDATA% for known dictionary filenames")
	show := flags.Bool("show", false, "discover, read, and merge as normal, then list eligible targets without modifying any file")
	backup := flags.Bool("backup", false, "write timestamped backup files before replacing dictionaries")
	verbose := flags.Bool("verbose", false, "show valid words contributed by each readable dictionary")
	basePath := flags.String("base", "", "seed the merged word list from a line-based base file")
	lengthSpec := flags.String("length", "", "keep entries with normalized length N, MIN..MAX, MIN.., or ..MAX")
	clean := flags.Bool("clean", false, "normalize, dedupe, sort, validate, and rewrite eligible dictionaries")
	var insertTerms repeatedStrings
	var loadFiles repeatedStrings
	var trimTerms repeatedStrings
	flags.Var(&insertTerms, "insert", "insert a word or quoted phrase into writable dictionaries; may be repeated")
	flags.Var(&loadFiles, "load", "load words or phrases from a file, one per line; may be repeated")
	flags.Var(&trimTerms, "trim", "trim a word or quoted phrase from writable dictionaries; may be repeated")
	flags.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage: bigdict.exe [--deep] [--show] [--backup] [--verbose] [--clean] [--base PATH] [--length RANGE] [--insert WORD] [--load PATH] [--trim WORD]")
		_, _ = fmt.Fprintln(stderr, "       bigdict.exe [--deep] [--show] [--backup] [--verbose] [--clean] [--base PATH] [--length RANGE] insert WORD [WORD...]")
		_, _ = fmt.Fprintln(stderr, "       bigdict.exe [--deep] [--show] [--backup] [--verbose] [--clean] [--base PATH] [--length RANGE] load PATH [PATH...]")
		_, _ = fmt.Fprintln(stderr, "       bigdict.exe [--deep] [--show] [--backup] [--verbose] [--clean] [--base PATH] [--length RANGE] trim WORD [WORD...]")
		_, _ = fmt.Fprintln(stderr, "       bigdict.exe --version")
		flags.PrintDefaults()
	}

	if len(args) == 1 && isVersionAlias(args[0]) {
		_, _ = fmt.Fprintf(stdout, "bigdict %s\n", version)
		return toolkiterrors.ExitSuccess
	}
	for index, arg := range args {
		if toolkitcli.IsHelpAlias(arg) || isAdditionalHelpAlias(arg) {
			args[index] = "--help"
		}
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return toolkiterrors.ExitSuccess
		}
		return toolkiterrors.ExitUsage
	}
	minLength, maxLength, err := parseLengthRange(*lengthSpec)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Error: invalid --length value %q: %v\n", *lengthSpec, err)
		flags.Usage()
		return toolkiterrors.ExitUsage
	}
	if code := applyCommandArgs(flags.Args(), &insertTerms, &loadFiles, &trimTerms, stderr); code != toolkiterrors.ExitSuccess {
		flags.Usage()
		return code
	}

	if flags.NArg() != 0 && !isMutationCommand(flags.Arg(0)) {
		_, _ = fmt.Fprintf(stderr, "Error: unexpected argument: %s\n", flags.Arg(0))
		return toolkiterrors.ExitUsage
	}

	rep := pipeline.Run(pipeline.Options{
		ScanAppData: *deep,
		List:        *show,
		Backup:      *backup,
		Verbose:     *verbose,
		BasePath:    *basePath,
		MinLength:   minLength,
		MaxLength:   maxLength,
		Clean:       *clean,
		InsertTerms: []string(insertTerms),
		LoadFiles:   []string(loadFiles),
		TrimTerms:   []string(trimTerms),
	})

	rep.Print(stdout, stderr)
	return rep.ExitCode()
}

func applyCommandArgs(args []string, insertTerms, loadFiles, trimTerms *repeatedStrings, stderr io.Writer) int {
	if len(args) == 0 {
		return toolkiterrors.ExitSuccess
	}

	command := args[0]
	values := args[1:]
	switch command {
	case "insert":
		if len(values) == 0 {
			_, _ = fmt.Fprintln(stderr, "Error: insert requires at least one word or quoted phrase")
			return toolkiterrors.ExitUsage
		}
		*insertTerms = append(*insertTerms, values...)
	case "load":
		if len(values) == 0 {
			_, _ = fmt.Fprintln(stderr, "Error: load requires at least one path")
			return toolkiterrors.ExitUsage
		}
		*loadFiles = append(*loadFiles, values...)
	case "trim":
		if len(values) == 0 {
			_, _ = fmt.Fprintln(stderr, "Error: trim requires at least one word or quoted phrase")
			return toolkiterrors.ExitUsage
		}
		*trimTerms = append(*trimTerms, values...)
	default:
		return toolkiterrors.ExitSuccess
	}
	return toolkiterrors.ExitSuccess
}

func isMutationCommand(arg string) bool {
	switch arg {
	case "insert", "load", "trim":
		return true
	default:
		return false
	}
}

func isAdditionalHelpAlias(arg string) bool {
	switch arg {
	case "-?", "/h", "help":
		return true
	default:
		return false
	}
}

func isVersionAlias(arg string) bool {
	switch arg {
	case "-V", "--version", "/version", "ver", "version":
		return true
	default:
		return false
	}
}

func parseLengthRange(spec string) (minLength, maxLength int, err error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return 0, 0, nil
	}

	if strings.Contains(spec, "..") {
		parts := strings.Split(spec, "..")
		if len(parts) != 2 {
			return 0, 0, fmt.Errorf("use N, MIN..MAX, MIN.., or ..MAX")
		}
		if strings.TrimSpace(parts[0]) != "" {
			minLength, err = parsePositiveLength(strings.TrimSpace(parts[0]))
			if err != nil {
				return 0, 0, err
			}
		}
		if strings.TrimSpace(parts[1]) != "" {
			maxLength, err = parsePositiveLength(strings.TrimSpace(parts[1]))
			if err != nil {
				return 0, 0, err
			}
		}
		if minLength == 0 && maxLength == 0 {
			return 0, 0, fmt.Errorf("at least one bound is required")
		}
		if maxLength > 0 && minLength > maxLength {
			return 0, 0, fmt.Errorf("minimum length exceeds maximum length")
		}
		return minLength, maxLength, nil
	}

	exact, err := parsePositiveLength(spec)
	if err != nil {
		return 0, 0, err
	}
	return exact, exact, nil
}

func parsePositiveLength(value string) (int, error) {
	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("length must be a positive integer")
	}
	if n < 1 {
		return 0, fmt.Errorf("length must be at least 1")
	}
	return n, nil
}
