package main

import (
	"bytes"
	"strings"
	"testing"

	toolkiterrors "github.com/m8urnett/toolkit/errors"
)

func TestRunHelpAliases(t *testing.T) {
	for _, alias := range []string{"-h", "--help", "-?", "/?", "/h", "/help", "help"} {
		t.Run(alias, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run([]string{alias}, &stdout, &stderr); code != toolkiterrors.ExitSuccess {
				t.Fatalf("run(%q) exit code = %d, want %d", alias, code, toolkiterrors.ExitSuccess)
			}
			if !strings.Contains(stderr.String(), "Usage:") {
				t.Fatalf("run(%q) help output missing usage: %q", alias, stderr.String())
			}
		})
	}
}

func TestRunVersionAliases(t *testing.T) {
	for _, alias := range []string{"-V", "--version", "/version", "ver", "version"} {
		t.Run(alias, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run([]string{alias}, &stdout, &stderr); code != toolkiterrors.ExitSuccess {
				t.Fatalf("run(%q) exit code = %d, want %d", alias, code, toolkiterrors.ExitSuccess)
			}
			if got := stdout.String(); got != "bigdict 0.12.0\n" {
				t.Fatalf("run(%q) output = %q", alias, got)
			}
			if stderr.Len() != 0 {
				t.Fatalf("run(%q) stderr = %q, want empty", alias, stderr.String())
			}
		})
	}
}

func TestApplyCommandArgs(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantAdds   string
		wantFiles  string
		wantDelete string
		wantCode   int
	}{
		{name: "insert", args: []string{"insert", "hello", "two words"}, wantAdds: "hello,two words"},
		{name: "load", args: []string{"load", "words.txt"}, wantFiles: "words.txt"},
		{name: "trim", args: []string{"trim", "hello"}, wantDelete: "hello"},
		{name: "unknown", args: []string{"unexpected"}, wantCode: toolkiterrors.ExitSuccess},
		{name: "missing insert value", args: []string{"insert"}, wantCode: toolkiterrors.ExitUsage},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var addTerms, addFiles, deleteTerms repeatedStrings
			var stderr bytes.Buffer
			wantCode := test.wantCode
			if wantCode == 0 {
				wantCode = toolkiterrors.ExitSuccess
			}
			if got := applyCommandArgs(test.args, &addTerms, &addFiles, &deleteTerms, &stderr); got != wantCode {
				t.Fatalf("applyCommandArgs() = %d, want %d; stderr=%q", got, wantCode, stderr.String())
			}
			if got := strings.Join(addTerms, ","); got != test.wantAdds {
				t.Fatalf("addTerms = %q, want %q", got, test.wantAdds)
			}
			if got := strings.Join(addFiles, ","); got != test.wantFiles {
				t.Fatalf("addFiles = %q, want %q", got, test.wantFiles)
			}
			if got := strings.Join(deleteTerms, ","); got != test.wantDelete {
				t.Fatalf("deleteTerms = %q, want %q", got, test.wantDelete)
			}
		})
	}
}

func TestRunRejectsPositionalArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"unexpected"}, &stdout, &stderr); code != toolkiterrors.ExitUsage {
		t.Fatalf("exit code = %d, want %d", code, toolkiterrors.ExitUsage)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
}

func TestRunHelpUsesCurrentFlagNames(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--help"}, &stdout, &stderr); code != toolkiterrors.ExitSuccess {
		t.Fatalf("exit code = %d, want %d", code, toolkiterrors.ExitSuccess)
	}
	help := stderr.String()
	for _, want := range []string{"--deep", "--show", "--insert", "--load", "--trim", "--base", "--length", "--clean", "--version"} {
		if !strings.Contains(help, want) {
			t.Fatalf("help missing %s: %q", want, help)
		}
	}
	for _, old := range []string{"--scan-appdata", "--list", "--add", "--add-file", "--delete"} {
		if strings.Contains(help, old) {
			t.Fatalf("help still contains old flag %s: %q", old, help)
		}
	}
}

func TestParseLengthRange(t *testing.T) {
	tests := []struct {
		spec    string
		wantMin int
		wantMax int
		wantErr bool
	}{
		{spec: "", wantMin: 0, wantMax: 0},
		{spec: "5", wantMin: 5, wantMax: 5},
		{spec: "3..12", wantMin: 3, wantMax: 12},
		{spec: "3..", wantMin: 3, wantMax: 0},
		{spec: "..12", wantMin: 0, wantMax: 12},
		{spec: "12..3", wantErr: true},
		{spec: "0", wantErr: true},
		{spec: "..", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.spec, func(t *testing.T) {
			gotMin, gotMax, err := parseLengthRange(test.spec)
			if test.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotMin != test.wantMin || gotMax != test.wantMax {
				t.Fatalf("parseLengthRange(%q) = %d, %d; want %d, %d", test.spec, gotMin, gotMax, test.wantMin, test.wantMax)
			}
		})
	}
}
