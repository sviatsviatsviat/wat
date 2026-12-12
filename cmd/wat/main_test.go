package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const (
	cmdCheck    = "check"
	cmdDoctor   = "doctor"
	cmdHook     = "hook"
	cmdVersion  = "version"
	unknownName = "nosuch"
	unknownFlag = "unknown flag"

	demoModuleName = "demo"
	dirtyOff       = `{"demo": {"dirty": {"enabled": false}}}`
)

func TestRun_invalidUsage(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "no arguments", want: "wat: error: expected one of"},
		{name: "unknown command", args: []string{unknownName}, want: "wat: error: unexpected argument nosuch"},
		{name: "help command", args: []string{"help"}, want: "wat: error: unexpected argument help"},
		{name: "root version flag", args: []string{"--version"}, want: "wat: error: unknown flag --version"},
		{name: unknownFlag, args: []string{cmdCheck, "--nosuch"}, want: "wat: error: unknown flag --nosuch"},
		{name: "extra argument", args: []string{cmdInit, "a"}, want: "wat: error: unexpected argument a"},
		{name: "argument to a command without any", args: []string{cmdDoctor, "x"}, want: "wat: error: unexpected argument x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
			if code := run(tt.args, &cli{}, out, errOut); code != exitUsage {
				t.Fatalf("exit = %d, want %d", code, exitUsage)
			}
			if !strings.Contains(errOut.String(), tt.want) {
				t.Errorf("stderr missing %q:\n%s", tt.want, errOut.String())
			}
			if out.Len() != 0 {
				t.Errorf("stdout = %q, want empty", out.String())
			}
		})
	}
}

func TestOpenProject(t *testing.T) {
	root := hooktest.Project(t, "{}")
	got := openProject(func() (string, error) { return root, nil }, initModules)
	if got.err != nil || got.root != root {
		t.Fatalf("openProject = root %q, %v, want %q", got.root, got.err, root)
	}

	empty := t.TempDir()
	got = openProject(func() (string, error) { return empty, nil }, initModules)
	if got.err != nil || got.root != empty || len(got.checks) == 0 {
		t.Fatalf("openProject without .wat.json = %+v, want the defaults", got)
	}

	boom := errors.New("boom")
	got = openProject(func() (string, error) { return "", boom }, initModules)
	if !errors.Is(got.err, boom) || got.root != "" {
		t.Fatalf("openProject = root %q, %v, want the getwd error", got.root, got.err)
	}
}

// The check behavior is covered in the checkcmd package; these tests cover
// what the command layer adds: flag parsing, help and the exit-code mapping.
func TestRunCheck_exitCodes(t *testing.T) {
	mods := []hooktest.Module{{Name: demoModuleName, Checks: []hooktest.Check{
		{Name: "clean", Run: func(context.Context, *checksapi.Repo) error { return nil }},
		{Name: "dirty", Run: func(_ context.Context, repo *checksapi.Repo) error {
			repo.Fail("x.md:2", "broken")
			return nil
		}},
	}}}

	for _, tt := range runCheckExitCodesCases {
		t.Run(tt.name, func(t *testing.T) {
			root := hooktest.Project(t, tt.config)

			outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}
			commands := fixtureCLI(root, hooktest.Build(hooktest.Agents(), mods...), outBuf, errBuf)

			code := run(append([]string{cmdCheck}, tt.args...), commands, outBuf, errBuf)

			if code != tt.wantCode {
				t.Fatalf("exit = %d, want %d\nstdout:\n%s\nstderr:\n%s", code, tt.wantCode, outBuf.String(), errBuf.String())
			}
			if outBuf.String() != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", outBuf.String(), tt.wantStdout)
			}
			if tt.wantStderr == "" && errBuf.Len() != 0 {
				t.Errorf("stderr = %q, want empty", errBuf.String())
			}
			if !strings.Contains(errBuf.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", errBuf.String(), tt.wantStderr)
			}
		})
	}
}

type runCheckExitCodesCase struct {
	name       string
	config     string
	args       []string
	wantCode   int
	wantStdout string
	wantStderr string
}

var runCheckExitCodesCases = []runCheckExitCodesCase{
	{name: "clean", config: dirtyOff, wantCode: exitOK},
	{
		name:       "findings",
		config:     `{"demo": {"clean": {"enabled": false}}}`,
		wantCode:   exitUsage,
		wantStdout: "demo.dirty: x.md:2: broken\n",
	},
	{
		name:       "invalid usage",
		config:     dirtyOff,
		args:       []string{"demo.nope"},
		wantCode:   exitUsage,
		wantStderr: `no enabled check matches "demo.nope"`,
	},
	{
		name:       "invalid configuration",
		config:     unknownModuleFile,
		wantCode:   exitRuntimeFailure,
		wantStderr: unknownModuleProblem,
	},
	{
		name:       unknownFlag,
		args:       []string{"-x"},
		wantCode:   exitUsage,
		wantStderr: "wat: error: unknown flag -x",
	},
}
