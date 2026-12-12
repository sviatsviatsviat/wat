package main

import (
	"fmt"
	"io"
	"runtime/debug"
	"strings"
	"time"
)

type versionCmd struct {
	stdout io.Writer
	stderr io.Writer
}

func (c versionCmd) Run() error {
	info, ok := debug.ReadBuildInfo()
	return status(runVersion(moduleVersion(versionOverride, info, ok), c.stdout, c.stderr))
}

const versionHelp = `Print the module version of this wat build.

Tagged installs print the release tag (for example v0.4.0-alpha). Local builds with VCS
stamping print a pseudo-version. Builds without module or VCS version information fail.`

func (versionCmd) Help() string { return versionHelp }

var versionOverride string

func runVersion(version string, stdout, stderr io.Writer) int {
	if version == "" {
		_, _ = fmt.Fprintln(stderr, "wat version: determine wat module version (build with -buildvcs=true or use a tagged build)")
		return exitRuntimeFailure
	}
	_, _ = fmt.Fprintln(stdout, version)
	return exitOK
}

func moduleVersion(override string, info *debug.BuildInfo, ok bool) string {
	// The e2e tests set the override with -ldflags -X, because linked git
	// worktrees often lack VCS stamps.
	if v := strings.TrimSpace(override); v != "" {
		return v
	}
	if !ok {
		return ""
	}
	if v := strings.TrimSpace(info.Main.Version); v != "" && v != "(devel)" {
		return v
	}

	var revision string
	var t time.Time
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.time":
			parsed, err := time.Parse(time.RFC3339, s.Value)
			if err == nil {
				t = parsed.UTC()
			}
		}
	}
	if revision == "" || t.IsZero() {
		return ""
	}
	short := revision
	if len(short) > 12 {
		short = short[:12]
	}
	return fmt.Sprintf("v0.0.0-%s-%s", t.Format("20060102150405"), short)
}
