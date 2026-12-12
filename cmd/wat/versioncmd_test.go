package main

import (
	"bytes"
	"runtime/debug"
	"strings"
	"testing"
)

func TestRunVersion_printsModuleVersion(t *testing.T) {
	var outBuf, errBuf bytes.Buffer

	code := runVersion("v0.1.1-alpha", &outBuf, &errBuf)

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

	code := runVersion("", &outBuf, &errBuf)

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

func TestModuleVersion(t *testing.T) {
	const tagged = "v0.2.0"
	devel := debug.Module{Version: "(devel)"}
	tests := []struct {
		name     string
		override string
		info     *debug.BuildInfo
		want     string
	}{
		{name: "the override wins", override: "  v0.1.1-alpha  ", info: &debug.BuildInfo{Main: debug.Module{Version: tagged}}, want: "v0.1.1-alpha"},
		{name: "the module version", info: &debug.BuildInfo{Main: debug.Module{Version: tagged}}, want: tagged},
		{
			name: "a pseudo-version of the VCS stamp",
			info: &debug.BuildInfo{Main: devel, Settings: []debug.BuildSetting{
				{Key: "vcs.revision", Value: "0123456789abcdef"},
				{Key: "vcs.time", Value: "2026-07-26T12:00:00Z"},
			}},
			want: "v0.0.0-20260726120000-0123456789ab",
		},
		{name: "a build without a VCS stamp", info: &debug.BuildInfo{Main: devel}},
		{name: "no build information"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := moduleVersion(tt.override, tt.info, tt.info != nil); got != tt.want {
				t.Fatalf("moduleVersion = %q, want %q", got, tt.want)
			}
		})
	}
}
