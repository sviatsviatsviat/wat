package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/initproj"
)

const (
	cmdInit = "init"
)

func useInitModules(t *testing.T, mods []modules.Module) {
	t.Helper()
	prev := watInitDepsFn
	watInitDepsFn = func() initDeps {
		return initDeps{Deps: initproj.DefaultDeps(), Modules: mods}
	}
	t.Cleanup(func() { watInitDepsFn = prev })
}

// initDemoModules is the one module whose check config init writes in these tests.
func initDemoModules() []modules.Module {
	return []modules.Module{{Name: demoModuleName, Summary: "a demo", Checks: []checksapi.Check{
		{Name: "one", Summary: "first", Run: func(context.Context, *checksapi.Repo) error { return nil }},
	}}}
}

// The files init writes are covered in the initproj package; these tests cover
// what the command layer adds: the path argument, help and the exit-code mapping.
func TestRunInit_writesUnderPathArgument(t *testing.T) {
	dir := t.TempDir()
	outBuf, errBuf := captureStreams(t)
	useInitModules(t, initDemoModules())

	code := run([]string{cmdInit, dir})

	if code != exitOK {
		t.Fatalf("exit = %d, stderr = %q", code, errBuf.String())
	}
	if want := "created .wat/\ncreated .wat/demo.toml\n"; outBuf.String() != want {
		t.Fatalf("stdout = %q, want %q", outBuf.String(), want)
	}
	if errBuf.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", errBuf.String())
	}
	data, err := os.ReadFile(filepath.Join(dir, ".wat", "demo.toml"))
	if err != nil || !strings.Contains(string(data), "[checks.one]\nenabled = true\n") {
		t.Fatalf("demo.toml = %q, err = %v", data, err)
	}
}

func TestRunInit_rerunKeepsFiles(t *testing.T) {
	dir := t.TempDir()
	outBuf, _ := captureStreams(t)
	useInitModules(t, initDemoModules())

	if code := run([]string{cmdInit, dir}); code != exitOK {
		t.Fatalf("first exit = %d", code)
	}
	outBuf.Reset()
	if code := run([]string{cmdInit, dir}); code != exitOK {
		t.Fatalf("second exit = %d", code)
	}
	if want := "kept .wat/\nkept .wat/demo.toml\n"; outBuf.String() != want {
		t.Fatalf("stdout = %q, want %q", outBuf.String(), want)
	}
}

func TestRunInit_usageErrors(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantStderr string
	}{
		{name: "too many arguments", args: []string{cmdInit, "a", "b"}, wantStderr: "at most one optional path"},
		{name: "removed flag", args: []string{cmdInit, "--force"}, wantStderr: "wat init:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errBuf := captureStreams(t)
			if code := run(tt.args); code != exitUsage {
				t.Fatalf("exit = %d, want %d", code, exitUsage)
			}
			if !strings.Contains(errBuf.String(), tt.wantStderr) {
				t.Fatalf("stderr = %q", errBuf.String())
			}
		})
	}
}

func TestRunInit_pathIsFile(t *testing.T) {
	dir := hooktest.ProjectWithConfigFile(t)
	_, errBuf := captureStreams(t)
	useInitModules(t, initDemoModules())
	if code := run([]string{cmdInit, dir}); code != exitRuntimeFailure {
		t.Fatalf("exit = %d, want %d", code, exitRuntimeFailure)
	}
	if !strings.Contains(errBuf.String(), "wat init:") {
		t.Fatalf("stderr = %q", errBuf.String())
	}
}

func TestRunInit_help(t *testing.T) {
	assertCommandHelp(t, cmdInit, "wat init [path]", ".wat/<module>.toml", "never\noverwritten")
}
