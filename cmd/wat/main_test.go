package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"

	claudepre "github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/pretooluse"
	claudeportable "github.com/sviatsviatsviat/wat/internal/hookapis/claude/portable"
	copilotportable "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/portable"
	cursorpre "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/pretooluse"
	cursorportable "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/portable"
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
	agentCursor      = "cursor"
	cursorShellEvent = "preToolUse"
	cursorShellInput = `{"hook_event_name":"preToolUse","tool_name":"Shell","tool_input":{"command":"ls"}}`
	claudeShellInput = `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"ls"}}`
	denyReason       = "keep out"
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
	return newCLI(shared.OpenProject(getwd, build), out, errOut)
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

func testHookCLI(root, stdin string, out, errOut io.Writer) *cli {
	build := hooktest.Build(hooktest.Agents(), hookModule()...)
	commands := fixtureCLI(root, build, out, errOut)
	found := shared.OpenProject(func() (string, error) { return root, nil }, build)
	commands.Hook = hookcmd.New(hookcmd.Deps{
		Root: root, Hooks: found.Hooks, ProjectErr: found.Err,
		Stdin: strings.NewReader(stdin), Stdout: out, Stderr: errOut,
	})
	return commands
}

func hookModule() []hooktest.Module {
	return []hooktest.Module{{Name: demoModuleName, Hooks: []common.Hook{
		common.ResultHook[claudepre.Event, *claudepre.Output]{Run: func(context.Context, common.Env, claudepre.Event) (*claudepre.Output, error) {
			return claudepre.Ask(denyReason), nil
		}},
		common.ResultHook[cursorpre.Event, common.Output]{Run: func(context.Context, common.Env, cursorpre.Event) (common.Output, error) {
			return hooktest.BlockOutput(denyReason), nil
		}},
	}}}
}

// The dispatch behavior is covered in the hookcmd package; these tests cover
// what the command layer adds: flag parsing, help and the exit-code mapping.
func TestRunHook_exitCodes(t *testing.T) {
	for _, tt := range runHookExitCodesCases {
		t.Run(tt.name, func(t *testing.T) {
			config := `{"demo": {"enabled": false}}`
			if tt.enabled {
				config = ""
			}
			root := hooktest.Project(t, config)
			outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}
			stdin := tt.stdin
			if stdin == "" {
				stdin = cursorShellInput
			}
			code := run(append([]string{cmdHook}, tt.args...), testHookCLI(root, stdin, outBuf, errBuf), outBuf, errBuf)

			if code != tt.wantCode {
				t.Fatalf("exit = %d, want %d\nstdout:\n%s\nstderr:\n%s", code, tt.wantCode, outBuf.String(), errBuf.String())
			}
			if tt.wantStdout == "" && outBuf.Len() != 0 {
				t.Errorf("stdout = %q, want empty", outBuf.String())
			}
			if !strings.Contains(outBuf.String(), tt.wantStdout) {
				t.Errorf("stdout = %q, want it to contain %q", outBuf.String(), tt.wantStdout)
			}
			if !strings.Contains(errBuf.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", errBuf.String(), tt.wantStderr)
			}
		})
	}
}

type runHookExitCodesCase struct {
	name       string
	enabled    bool
	args       []string
	stdin      string
	wantCode   int
	wantStderr string
	wantStdout string
}

var runHookExitCodesCases = []runHookExitCodesCase{
	{
		name:       "hook block passes through",
		enabled:    true,
		args:       []string{flagAgent, agentCursor, flagEvent, cursorShellEvent},
		wantCode:   2,
		wantStdout: denyReason,
	},
	{
		name:     "disabled module does nothing",
		args:     []string{flagAgent, agentCursor, flagEvent, cursorShellEvent},
		wantCode: exitOK,
	},
	{
		name:     "event without hooks",
		enabled:  true,
		args:     []string{flagAgent, agentClaude, flagEvent, stopEvent},
		wantCode: exitOK,
	},
	{
		name:       "missing event",
		enabled:    true,
		args:       []string{flagAgent, agentClaude},
		wantCode:   shared.ExitUsage,
		wantStderr: "--agent and --event are required",
	},
	{
		name:       "missing agent",
		enabled:    true,
		args:       []string{flagEvent, stopEvent},
		wantCode:   shared.ExitUsage,
		wantStderr: "--agent and --event are required",
	},
	{
		name:       "unknown agent",
		enabled:    true,
		args:       []string{flagAgent, unknownName, flagEvent, stopEvent},
		wantCode:   shared.ExitUsage,
		wantStderr: "unknown agent dialect",
	},
	{
		name:       "positional argument",
		args:       []string{flagAgent, agentClaude, flagEvent, stopEvent, "extra"},
		wantCode:   shared.ExitUsage,
		wantStderr: "unexpected argument extra",
	},
	{
		name:       unknownFlag,
		args:       []string{"-x"},
		wantCode:   shared.ExitUsage,
		wantStderr: "wat: error: unknown flag -x",
	},
	{
		name:       "hook failure fail-closed",
		enabled:    true,
		args:       []string{flagAgent, agentCursor, flagEvent, cursorShellEvent, flagFailClosed},
		stdin:      "not json",
		wantCode:   2,
		wantStderr: "decode",
	},
	{
		name:       "hook failure fail-open",
		enabled:    true,
		args:       []string{flagAgent, agentCursor, flagEvent, cursorShellEvent},
		stdin:      "not json",
		wantCode:   shared.ExitUsage,
		wantStderr: "decode",
	},
	{
		name:       "agent alias",
		enabled:    true,
		args:       []string{flagAgent, "claude-code", flagEvent, "PreToolUse"},
		stdin:      claudeShellInput,
		wantCode:   exitOK,
		wantStdout: denyReason,
	},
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
			code := run(append([]string{cmdHook}, tt.args...), testHookCLI(root, `{}`, outBuf, errBuf), outBuf, errBuf)

			if code != tt.wantCode {
				t.Fatalf("exit = %d, want %d", code, tt.wantCode)
			}
			if outBuf.Len() != 0 || !strings.Contains(errBuf.String(), "wat hook:") {
				t.Fatalf("stdout = %q, stderr = %q", outBuf.String(), errBuf.String())
			}
		})
	}
}

func TestRunDoctor_passesAfterInstall(t *testing.T) {
	root := t.TempDir()
	watAbs := filepath.Join(root, "bin", watBinary)
	build := hooktest.Build(hooktest.Agents(claudeportable.Register, copilotportable.Register, cursorportable.Register), hooktest.StopModule())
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
	found := shared.OpenProject(func() (string, error) { return "", errors.New("boom") }, build)

	code := run([]string{cmdDoctor}, newCLI(found, outBuf, errBuf), outBuf, errBuf)

	if code != shared.ExitRuntimeFailure || outBuf.Len() != 0 || !strings.Contains(errBuf.String(), "getwd: boom") {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q, want only the getwd error", code, outBuf.String(), errBuf.String())
	}
}
