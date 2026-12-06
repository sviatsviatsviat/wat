package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/initproj"
	"github.com/sviatsviatsviat/wat/internal/module"
)

func useInitModules(t *testing.T, mods []module.Module) {
	t.Helper()
	prev := watInitDepsFn
	watInitDepsFn = func() initDeps {
		return initDeps{Deps: initproj.DefaultDeps(), Modules: mods}
	}
	t.Cleanup(func() { watInitDepsFn = prev })
}

// The files init writes are covered in the initproj package; these tests cover
// what the command layer adds: the path argument, help and the exit-code mapping.
func TestRunInit(t *testing.T) {
	mods := []module.Module{{Name: "demo", Summary: "a demo", Checks: []module.Check{
		{Name: "one", Summary: "first", Run: func(context.Context, *module.Repo) error { return nil }},
	}}}

	t.Run("writes under the path argument", func(t *testing.T) {
		dir := t.TempDir()
		outBuf, errBuf := captureStreams(t)
		useInitModules(t, mods)

		code := run([]string{"init", dir})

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
	})

	t.Run("re-run keeps files", func(t *testing.T) {
		dir := t.TempDir()
		outBuf, _ := captureStreams(t)
		useInitModules(t, mods)

		if code := run([]string{"init", dir}); code != exitOK {
			t.Fatalf("first exit = %d", code)
		}
		outBuf.Reset()
		if code := run([]string{"init", dir}); code != exitOK {
			t.Fatalf("second exit = %d", code)
		}
		if want := "kept .wat/\nkept .wat/demo.toml\n"; outBuf.String() != want {
			t.Fatalf("stdout = %q, want %q", outBuf.String(), want)
		}
	})

	t.Run("too many arguments", func(t *testing.T) {
		_, errBuf := captureStreams(t)
		if code := run([]string{"init", "a", "b"}); code != exitUsage {
			t.Fatalf("exit = %d, want %d", code, exitUsage)
		}
		if !strings.Contains(errBuf.String(), "at most one optional path") {
			t.Fatalf("stderr = %q", errBuf.String())
		}
	})

	t.Run("removed flag", func(t *testing.T) {
		_, errBuf := captureStreams(t)
		if code := run([]string{"init", "--force"}); code != exitUsage {
			t.Fatalf("exit = %d, want %d", code, exitUsage)
		}
		if !strings.Contains(errBuf.String(), "wat init:") {
			t.Fatalf("stderr = %q", errBuf.String())
		}
	})

	t.Run("path is a file", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, ".wat"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, errBuf := captureStreams(t)
		useInitModules(t, mods)
		if code := run([]string{"init", dir}); code != exitRuntimeFailure {
			t.Fatalf("exit = %d, want %d", code, exitRuntimeFailure)
		}
		if !strings.Contains(errBuf.String(), "wat init:") {
			t.Fatalf("stderr = %q", errBuf.String())
		}
	})
}

func TestRunInit_help(t *testing.T) {
	outBuf, errBuf := captureStreams(t)

	if code := run([]string{"init", "-h"}); code != exitOK {
		t.Fatalf("exit = %d, want %d", code, exitOK)
	}
	for _, want := range []string{"wat init [path]", ".wat/<module>.toml", "never\noverwritten"} {
		if !strings.Contains(outBuf.String(), want) {
			t.Errorf("stdout missing %q:\n%s", want, outBuf.String())
		}
	}
	if errBuf.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", errBuf.String())
	}
}
