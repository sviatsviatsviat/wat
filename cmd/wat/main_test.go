package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor"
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

const (
	cmdInit     = "init"
	cmdInstall  = "install"
	agentClaude = "claude"
	watBinary   = "wat"

	unknownModuleFile    = `{"nope": {}}`
	unknownModuleProblem = `no module named "nope"`
)

const exitOK = 0

const (
	agentCursor = "cursor"
)

const (
	flagEvent = "--event"
)

const (
	flagAgent      = "--agent"
	flagFailClosed = "--fail-closed"
	stopEvent      = "Stop"
)

func fixtureCLI(dir string, build func(settings.Config) *modules.Registry, out, errOut io.Writer) *cli {
	getwd := func() (string, error) { return dir, nil }
	return newCLI(initAgents(), getwd, build, out, errOut)
}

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
			if code := run(tt.args, &cli{}, out, errOut); code != shared.ExitUsage {
				t.Fatalf("exit = %d, want %d", code, shared.ExitUsage)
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
		wantCode:   shared.ExitUsage,
		wantStdout: "demo.dirty: x.md:2: broken\n",
	},
	{
		name:       "invalid usage",
		config:     dirtyOff,
		args:       []string{"demo.nope"},
		wantCode:   shared.ExitUsage,
		wantStderr: `no enabled check matches "demo.nope"`,
	},
	{
		name:       "invalid configuration",
		config:     unknownModuleFile,
		wantCode:   shared.ExitRuntimeFailure,
		wantStderr: unknownModuleProblem,
	},
	{
		name:       unknownFlag,
		args:       []string{"-x"},
		wantCode:   shared.ExitUsage,
		wantStderr: "wat: error: unknown flag -x",
	},
}

func testHookCLI(root string, out, errOut io.Writer) *cli {
	commands := fixtureCLI(root, hooktest.Build(hooktest.Agents()), out, errOut)
	commands.Hook.Stdin = strings.NewReader(`{}`)
	return commands
}

// The dispatch behavior is covered in the hookcmd package; these tests cover
// what the command layer adds: flag parsing, help and the exit-code mapping.
func TestRunHook_invalidUsage(t *testing.T) {
	const required = "--agent and --event are required"
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "missing event", args: []string{flagAgent, agentClaude}, want: required},
		{name: "missing agent", args: []string{flagEvent, stopEvent}, want: required},
		{name: "unknown agent", args: []string{flagAgent, unknownName, flagEvent, stopEvent}, want: "unknown agent dialect"},
		{name: "positional argument", args: []string{flagAgent, agentClaude, flagEvent, stopEvent, "extra"}, want: "unexpected argument extra"},
		{name: unknownFlag, args: []string{"-x"}, want: "wat: error: unknown flag -x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}
			commands := testHookCLI(hooktest.Project(t, ""), outBuf, errBuf)

			code := run(append([]string{cmdHook}, tt.args...), commands, outBuf, errBuf)

			if code != shared.ExitUsage || outBuf.Len() != 0 || !strings.Contains(errBuf.String(), tt.want) {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q, want %d and %q", code, outBuf.String(), errBuf.String(), shared.ExitUsage, tt.want)
			}
		})
	}
}

func TestRunHook_projectErrorsFailClosed(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
	}{
		{name: "open", args: []string{flagAgent, agentClaude, flagEvent, stopEvent}, wantCode: shared.ExitUsage},
		{name: "closed", args: []string{flagAgent, agentClaude, flagEvent, stopEvent, flagFailClosed}, wantCode: 2},
		{name: "closed cursor", args: []string{flagAgent, agentCursor, flagEvent, "stop", flagFailClosed}, wantCode: 2},
		// Copilot blocks on exit 1 and takes exit 2 for a warning.
		{name: "closed copilot", args: []string{flagAgent, "copilot", flagEvent, stopEvent, flagFailClosed}, wantCode: shared.ExitUsage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := hooktest.Project(t, `{"nosuch": {}}`)
			outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}
			code := run(append([]string{cmdHook}, tt.args...), testHookCLI(root, outBuf, errBuf), outBuf, errBuf)

			if code != tt.wantCode {
				t.Fatalf("exit = %d, want %d", code, tt.wantCode)
			}
			if outBuf.Len() != 0 || !strings.Contains(errBuf.String(), "wat hook:") {
				t.Fatalf("stdout = %q, stderr = %q", outBuf.String(), errBuf.String())
			}
		})
	}
}

func TestRun_aFailedLoadStopsTheCommandsThatNeedIt(t *testing.T) {
	build := hooktest.Build(hooktest.Agents(claude.Register, copilot.Register, cursor.Register), hooktest.StopModule())

	for _, command := range []string{cmdCheck, cmdInit, cmdInstall} {
		t.Run(command, func(t *testing.T) {
			root := hooktest.Project(t, unknownModuleFile)
			outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}

			code := run([]string{command}, fixtureCLI(root, build, outBuf, errBuf), outBuf, errBuf)

			want := fmt.Sprintf("wat %s: .wat.json: %s", command, unknownModuleProblem)
			if code != shared.ExitRuntimeFailure || outBuf.Len() != 0 || !strings.Contains(errBuf.String(), want) {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q, want %d and %q", code, outBuf.String(), errBuf.String(), shared.ExitRuntimeFailure, want)
			}
			// Neither a hook config nor anything else is written beside .wat.json.
			entries, err := os.ReadDir(root)
			if err != nil || len(entries) != 1 {
				t.Fatalf("directory holds %v, %v, want only .wat.json", entries, err)
			}
			data, err := os.ReadFile(filepath.Join(root, shared.WatFile))
			if err != nil || string(data) != unknownModuleFile {
				t.Fatalf(".wat.json = %q, %v, want it untouched", data, err)
			}
		})
	}

	t.Run(cmdDoctor, func(t *testing.T) {
		outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}

		code := run([]string{cmdDoctor}, fixtureCLI(hooktest.Project(t, unknownModuleFile), build, outBuf, errBuf), outBuf, errBuf)

		if code != 4 || !strings.Contains(outBuf.String(), "FAIL  config") || !strings.Contains(outBuf.String(), unknownModuleProblem) {
			t.Fatalf("exit = %d, stdout = %q, stderr = %q, want doctor's own report", code, outBuf.String(), errBuf.String())
		}
	})

	t.Run(cmdVersion, func(t *testing.T) {
		outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}

		run([]string{cmdVersion}, fixtureCLI(hooktest.Project(t, unknownModuleFile), build, outBuf, errBuf), outBuf, errBuf)

		if strings.Contains(errBuf.String(), unknownModuleProblem) {
			t.Fatalf("stderr = %q, want version to ignore the project", errBuf.String())
		}
	})
}

func TestRunDoctor_passesAfterInstall(t *testing.T) {
	root := t.TempDir()
	watAbs := filepath.Join(root, "bin", watBinary)
	build := hooktest.Build(hooktest.Agents(claude.Register, copilot.Register, cursor.Register), hooktest.StopModule())
	outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}

	code := run([]string{cmdInstall, "--wat-path", watAbs}, fixtureCLI(root, build, outBuf, errBuf), outBuf, errBuf)
	if code != exitOK {
		t.Fatalf("install exit = %d, stderr = %q", code, errBuf.String())
	}

	// The wired doctor looks wat up on the real PATH, so its own directory is put there.
	bin := filepath.Dir(watAbs)
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	name := watBinary
	if runtime.GOOS == "windows" {
		name = "wat.exe"
	}
	if err := os.WriteFile(filepath.Join(bin, name), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)

	code = run([]string{cmdDoctor}, fixtureCLI(root, build, outBuf, errBuf), outBuf, errBuf)

	if code != exitOK || strings.Contains(outBuf.String(), "FAIL") || strings.Contains(outBuf.String(), "WARN") {
		t.Fatalf("exit = %d\n%s", code, outBuf.String())
	}
}

func TestRunDoctor_noWorkingDirectory(t *testing.T) {
	outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}
	build := hooktest.Build(hooktest.Agents())
	getwd := func() (string, error) { return "", errors.New("boom") }

	code := run([]string{cmdDoctor}, newCLI(initAgents(), getwd, build, outBuf, errBuf), outBuf, errBuf)

	if code != shared.ExitRuntimeFailure || outBuf.Len() != 0 || !strings.Contains(errBuf.String(), "getwd: boom") {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q, want only the getwd error", code, outBuf.String(), errBuf.String())
	}
}
