package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

const (
	cmdInit = "init"

	// initDefaults is what init writes for the modules of testInitCLI when
	// nothing is configured.
	initDefaults = `{
  "demo": {
    "enabled": true,
    "one": {
      "enabled": true
    },
    "sized": {
      "enabled": true,
      "kib": 5
    }
  }
}
`
)

func testInitCLI(dir string) *cli {
	noop := func(context.Context, *checksapi.Repo) error { return nil }
	return fixtureCLI(dir, hooktest.Build(hooktest.Agents(), hooktest.Module{Name: demoModuleName, Checks: func(src setting.Source) []checksapi.Check {
		return []checksapi.Check{
			checksapi.Plain(src, "one", "first", noop),
			checksapi.New(src, "sized", "second", sizedOptions{KiB: 5}, func(context.Context, *checksapi.Repo, sizedOptions) error { return nil }),
		}
	}}))
}

func writeConfigFile(t *testing.T, dir, content string) string {
	t.Helper()
	path := filepath.Join(dir, ".wat.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// The effective configuration is covered in the config package and the file
// writing in initproj; these tests cover what the command layer adds: the path
// argument, the one load path, help and the exit-code mapping.
func TestRunInit_writesTheDefaultsUnderPathArgument(t *testing.T) {
	dir := t.TempDir()
	outBuf, errBuf := captureStreams(t)

	code := run([]string{cmdInit, dir}, testInitCLI(t.TempDir()))

	if code != exitOK {
		t.Fatalf("exit = %d, stderr = %q", code, errBuf.String())
	}
	if want := "created .wat.json\n"; outBuf.String() != want {
		t.Fatalf("stdout = %q, want %q", outBuf.String(), want)
	}
	if errBuf.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", errBuf.String())
	}
	data, err := os.ReadFile(filepath.Join(dir, ".wat.json"))
	if err != nil || string(data) != initDefaults {
		t.Fatalf(".wat.json = %q, err = %v, want %q", data, err, initDefaults)
	}
}

func TestRunInit_rewritesAnExistingFileWithTheEffectiveConfiguration(t *testing.T) {
	dir := t.TempDir()
	path := writeConfigFile(t, dir, `{"demo": {"enabled": false, "sized": {"kib": 9}}}`)
	outBuf, errBuf := captureStreams(t)

	code := run([]string{cmdInit, dir}, testInitCLI(t.TempDir()))

	if code != exitOK || errBuf.Len() != 0 {
		t.Fatalf("exit = %d, stderr = %q", code, errBuf.String())
	}
	if want := "updated .wat.json\n"; outBuf.String() != want {
		t.Fatalf("stdout = %q, want %q", outBuf.String(), want)
	}
	want := strings.NewReplacer(`"enabled": true,
    "one"`, `"enabled": false,
    "one"`, `"kib": 5`, `"kib": 9`).Replace(initDefaults)
	if data, err := os.ReadFile(path); err != nil || string(data) != want {
		t.Fatalf(".wat.json = %q, err = %v, want %q", data, err, want)
	}

	// Writing the effective configuration again changes nothing.
	outBuf.Reset()
	if code := run([]string{cmdInit, dir}, testInitCLI(t.TempDir())); code != exitOK {
		t.Fatalf("second exit = %d", code)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != want {
		t.Fatalf("second run changed .wat.json: %q, %v", data, err)
	}
}

func TestRunInit_anInvalidFileIsLeftUntouched(t *testing.T) {
	tests := []struct {
		name       string
		content    string
		wantStderr string
	}{
		{name: "an unknown module", content: `{"nope": {}}`, wantStderr: `.wat.json: no module named "nope"`},
		{name: "an unknown key", content: `{"demo": {"sized": {"kb": 1}}}`, wantStderr: "unknown key demo.sized.kb"},
		{name: "a rejected value", content: `{"demo": {"sized": {"kib": 0}}}`, wantStderr: "demo.sized.kib: must be at least 1"},
		{name: "invalid JSON", content: `{"demo": `, wantStderr: ".wat.json: jsontext: unexpected EOF"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := writeConfigFile(t, dir, tt.content)
			outBuf, errBuf := captureStreams(t)

			code := run([]string{cmdInit, dir}, testInitCLI(t.TempDir()))

			if code != exitRuntimeFailure {
				t.Fatalf("exit = %d, want %d", code, exitRuntimeFailure)
			}
			if outBuf.Len() != 0 || !strings.Contains(errBuf.String(), "wat init: ") || !strings.Contains(errBuf.String(), tt.wantStderr) {
				t.Fatalf("stdout = %q, stderr = %q, want a wat init diagnostic containing %q", outBuf.String(), errBuf.String(), tt.wantStderr)
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != tt.content {
				t.Fatalf(".wat.json = %q, %v, want it untouched", data, err)
			}
		})
	}
}

func TestRunInit_usageErrors(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantStderr string
	}{
		{name: "too many arguments", args: []string{cmdInit, "a", "b"}, wantStderr: "unexpected argument b"},
		{name: "removed flag", args: []string{cmdInit, "--force"}, wantStderr: "wat: error: unknown flag --force"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errBuf := captureStreams(t)
			if code := run(tt.args, &cli{}); code != exitUsage {
				t.Fatalf("exit = %d, want %d", code, exitUsage)
			}
			if !strings.Contains(errBuf.String(), tt.wantStderr) {
				t.Fatalf("stderr = %q", errBuf.String())
			}
		})
	}
}

func TestRunInit_pathIsFile(t *testing.T) {
	file := filepath.Join(hooktest.Project(t, ""), project.FileName)
	_, errBuf := captureStreams(t)
	if code := run([]string{cmdInit, file}, testInitCLI(t.TempDir())); code != exitRuntimeFailure {
		t.Fatalf("exit = %d, want %d", code, exitRuntimeFailure)
	}
	if !strings.Contains(errBuf.String(), "wat init:") {
		t.Fatalf("stderr = %q", errBuf.String())
	}
}

func TestRunInit_ignoresTheProjectItWasStartedIn(t *testing.T) {
	// init loads from its path argument, not from the project found from the
	// working directory: a broken project there does not stop it.
	elsewhere := t.TempDir()
	writeConfigFile(t, elsewhere, `{"nope": {}}`)
	dir := t.TempDir()
	captureStreams(t)

	if code := run([]string{cmdInit, dir}, testInitCLI(elsewhere)); code != exitOK {
		t.Fatalf("exit = %d, want %d", code, exitOK)
	}
}
