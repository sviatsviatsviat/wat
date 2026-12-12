package main

import (
	"bytes"
	"strings"
	"testing"
)

func runVersionWith(version string, out, errOut *bytes.Buffer) int {
	commands := &cli{Version: versionCmd{resolve: func() string { return version }, stdout: out, stderr: errOut}}
	return run([]string{cmdVersion}, commands, out, errOut)
}

func TestRunVersion_printsModuleVersion(t *testing.T) {
	var outBuf, errBuf bytes.Buffer

	code := runVersionWith("v0.1.1-alpha", &outBuf, &errBuf)

	if code != exitOK {
		t.Fatalf("exit = %d, want %d", code, exitOK)
	}
	if got := strings.TrimSpace(outBuf.String()); got != "v0.1.1-alpha" {
		t.Fatalf("stdout = %q, want %q", got, "v0.1.1-alpha")
	}
	if errBuf.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", errBuf.String())
	}
}

func TestRunVersion_missingBuildInfo(t *testing.T) {
	var outBuf, errBuf bytes.Buffer

	code := runVersionWith("", &outBuf, &errBuf)

	if code != exitRuntimeFailure {
		t.Fatalf("exit = %d, want %d", code, exitRuntimeFailure)
	}
	if outBuf.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", outBuf.String())
	}
	if !strings.Contains(errBuf.String(), "determine wat module version") {
		t.Fatalf("stderr = %q", errBuf.String())
	}
}
