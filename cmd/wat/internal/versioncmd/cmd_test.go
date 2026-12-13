package versioncmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun_printsModuleVersion(t *testing.T) {
	var outBuf bytes.Buffer

	err := New(Deps{Stdout: &outBuf}).report("v0.1.1-alpha")

	if err != nil {
		t.Fatalf("report = %v", err)
	}
	if got := strings.TrimSpace(outBuf.String()); got != "v0.1.1-alpha" {
		t.Fatalf("stdout = %q, want %q", got, "v0.1.1-alpha")
	}
}

func TestRun_missingBuildInfo(t *testing.T) {
	for _, version := range []string{"", "(devel)"} {
		var outBuf bytes.Buffer

		err := New(Deps{Stdout: &outBuf}).report(version)

		if err == nil || !strings.Contains(err.Error(), "determine wat module version") {
			t.Fatalf("report(%q) = %v, want a missing version error", version, err)
		}
		if outBuf.Len() != 0 {
			t.Fatalf("stdout = %q, want empty", outBuf.String())
		}
	}
}
