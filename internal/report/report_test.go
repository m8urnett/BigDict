package report

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	toolkiterrors "github.com/m8urnett/toolkit/errors"
)

var errTestFatal = errors.New("test fatal")

func TestPrintSeparatesDataAndDiagnostics(t *testing.T) {
	rep := &Report{
		List:            true,
		TotalDiscovered: 1,
		Warnings:        []string{"problem"},
		Notes:           []string{"note"},
	}
	var stdout, stderr bytes.Buffer
	rep.Print(&stdout, &stderr)

	if strings.Contains(stdout.String(), "problem") || strings.Contains(stdout.String(), "note") {
		t.Fatalf("stdout contains diagnostics: %q", stdout.String())
	}
	if strings.Contains(stderr.String(), "[WARN]") {
		t.Fatalf("stderr contains warning prefix: %q", stderr.String())
	}
	if !strings.Contains(stderr.String(), "* problem") ||
		!strings.Contains(stderr.String(), "[INFO] note") {
		t.Fatalf("stderr missing diagnostics: %q", stderr.String())
	}
}

func TestPrintFatalDoesNotUseWarningPrefix(t *testing.T) {
	rep := &Report{
		TotalDiscovered: 1,
		Fatal:           errTestFatal,
	}
	var stdout, stderr bytes.Buffer
	rep.Print(&stdout, &stderr)

	if strings.Contains(stderr.String(), "[WARN]") {
		t.Fatalf("stderr contains warning prefix: %q", stderr.String())
	}
	if !strings.Contains(stderr.String(), "fatal error: test fatal") {
		t.Fatalf("stderr missing fatal diagnostic: %q", stderr.String())
	}
}

func TestExitCodesUseToolkitContract(t *testing.T) {
	tests := []struct {
		name string
		rep  Report
		want int
	}{
		{name: "success", rep: Report{TotalDiscovered: 1}, want: toolkiterrors.ExitSuccess},
		{name: "warning", rep: Report{TotalDiscovered: 1, Warnings: []string{"warning"}}, want: toolkiterrors.ExitFindings},
		{name: "no targets", rep: Report{}, want: toolkiterrors.ExitInput},
		{name: "parse", rep: Report{TotalDiscovered: 1, ParseAttemptedCount: 1, ParseFailedCount: 1}, want: toolkiterrors.ExitParseData},
		{name: "write", rep: Report{TotalDiscovered: 1, WritableEligibleCount: 1, WriteFailedCount: 1}, want: toolkiterrors.ExitOutput},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.rep.ExitCode(); got != test.want {
				t.Fatalf("ExitCode() = %d, want %d", got, test.want)
			}
		})
	}
}
