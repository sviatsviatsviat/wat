package versioncmd

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
)

func TestRun_printsModuleVersion(t *testing.T) {
	var outBuf, errBuf bytes.Buffer

	err := New(Deps{Stdout: &outBuf, Stderr: &errBuf}).report("v0.1.1-alpha")

	if err != nil {
		t.Fatalf("report = %v", err)
	}
	if got := strings.TrimSpace(outBuf.String()); got != "v0.1.1-alpha" {
		t.Fatalf("stdout = %q, want %q", got, "v0.1.1-alpha")
	}
	if errBuf.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", errBuf.String())
	}
}

func TestRun_missingBuildInfo(t *testing.T) {
	for _, version := range []string{"", "(devel)"} {
		var outBuf, errBuf bytes.Buffer

		err := New(Deps{Stdout: &outBuf, Stderr: &errBuf}).report(version)

		var code shared.Status
		if !errors.As(err, &code) || code != shared.ExitRuntimeFailure {
			t.Fatalf("report(%q) = %v, want exit %d", version, err, shared.ExitRuntimeFailure)
		}
		if outBuf.Len() != 0 {
			t.Fatalf("stdout = %q, want empty", outBuf.String())
		}
		if !strings.Contains(errBuf.String(), "determine wat module version") {
			t.Fatalf("stderr = %q", errBuf.String())
		}
	}
}
