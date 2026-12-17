package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/checkcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/doctorcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/versioncmd"
	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const (
	cmdCheck       = "check"
	cmdDoctor      = "doctor"
	cmdHook        = "hook"
	cmdInit        = "init"
	flagAgent      = "--agent"
	flagEvent      = "--event"
	flagFailClosed = "--fail-closed"
	demoAgent      = "demo"
	demoEvent      = "Event"
)

func TestRun_invalidUsage(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "no arguments", want: "wat: error: expected one of"},
		{name: "unknown command", args: []string{"nosuch"}, want: "wat: error: unexpected argument nosuch"},
		{name: "help command", args: []string{"help"}, want: "wat: error: unexpected argument help"},
		{name: "root version flag", args: []string{"--version"}, want: "wat: error: unknown flag --version"},
		{name: "unknown check flag", args: []string{cmdCheck, "--nosuch"}, want: "wat: error: unknown flag --nosuch"},
		{name: "unknown hook flag", args: []string{cmdHook, "-x"}, want: "wat: error: unknown flag -x"},
		{name: "extra init argument", args: []string{cmdInit, "a"}, want: "wat: error: unexpected argument a"},
		{name: "extra hook argument", args: []string{cmdHook, flagAgent, demoAgent, flagEvent, demoEvent, "extra"}, want: "wat: error: unexpected argument extra"},
		{name: "extra doctor argument", args: []string{cmdDoctor, "x"}, want: "wat: error: unexpected argument x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := run(tt.args, &cli{}, &out, &errOut)
			if code != 1 || out.Len() != 0 || !strings.Contains(errOut.String(), tt.want) {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q, want exit 1 and %q on stderr", code, &out, &errOut, tt.want)
			}
		})
	}
}

func TestRunCheck_exitCodes(t *testing.T) {
	checks := []checks.Check{
		checks.New("demo", "clean", "", func(context.Context, *checks.Repo) error { return nil }),
		checks.New("demo", "dirty", "", func(_ context.Context, repo *checks.Repo) error {
			repo.Fail("x.md:2", "broken")
			return nil
		}),
		checks.New("demo", "error", "", func(context.Context, *checks.Repo) error {
			return errors.New("disk on fire")
		}),
	}
	tests := []struct {
		name, selector         string
		wantCode               int
		wantStdout, wantStderr string
	}{
		{name: "clean", selector: "demo.clean"},
		{name: "findings", selector: "demo.dirty", wantCode: 1, wantStdout: "demo.dirty: x.md:2: broken\n"},
		{name: "check error", selector: "demo.error", wantCode: 1, wantStderr: "demo.error: could not check: disk on fire\n"},
		{
			name: "unknown selector", selector: "demo.nope", wantCode: 1,
			wantStderr: "wat check: no enabled check matches \"demo.nope\": want module.check or module.*\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			commands := &cli{result: 2}
			commands.Check = checkcmd.New(checkcmd.Deps{Checks: checks, Stdout: &stdout, SetResult: func(code int) { commands.result = code }})

			code := run([]string{cmdCheck, tt.selector}, commands, &stdout, &stderr)

			if code != tt.wantCode || stdout.String() != tt.wantStdout || stderr.String() != tt.wantStderr {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q, want %d, %q, %q",
					code, &stdout, &stderr, tt.wantCode, tt.wantStdout, tt.wantStderr)
			}
		})
	}
}

func TestRunHook_passesFlagsAndExitStatus(t *testing.T) {
	var stdout, stderr bytes.Buffer
	calls := 0
	commands := new(cli)
	commands.Hook = hookcmd.New(hookcmd.Deps{
		GetRunner: func(agent string) (common.Runner, bool) {
			if agent != demoAgent {
				t.Fatalf("runner lookup = %q, want %q", agent, demoAgent)
			}
			return func(_ context.Context, call common.HookCall) int {
				calls++
				if call.Event != demoEvent || !call.FailClosed {
					t.Fatalf("runner got event %q, fail-closed = %t", call.Event, call.FailClosed)
				}
				return 2
			}, true
		},
		GetHooks:  func(string) []hooks.Hook { return nil },
		Stdout:    &stdout,
		Stderr:    &stderr,
		SetResult: func(code int) { commands.result = code },
	})

	code := run([]string{cmdHook, flagAgent, demoAgent, flagEvent, demoEvent, flagFailClosed}, commands, &stdout, &stderr)

	if code != 2 || stdout.Len() != 0 || stderr.Len() != 0 || calls != 1 {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q, runner calls = %d, want exit 2 and one call", code, &stdout, &stderr, calls)
	}
}

func TestRun_aFailedLoadStopsProjectCommands(t *testing.T) {
	loadErr := errors.New(`.wat.json: no module named "nope"`)
	hookArgs := []string{cmdHook, flagAgent, demoAgent, flagEvent, demoEvent}
	tests := []struct {
		name string
		args []string
	}{
		{name: cmdCheck, args: []string{cmdCheck}},
		{name: cmdInit, args: []string{cmdInit}},
		{name: "install", args: []string{"install"}},
		{name: cmdHook, args: hookArgs},
		{name: "hook fail closed", args: append(hookArgs, flagFailClosed)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &cli{loadErr: loadErr}, &stdout, &stderr)
			want := fmt.Sprintf("wat %s: %v\n", tt.args[0], loadErr)
			if code != 1 || stdout.Len() != 0 || stderr.String() != want {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q, want exit 1 and %q on stderr", code, &stdout, &stderr, want)
			}
		})
	}
}

func TestRunDoctor_reportsLoadFailure(t *testing.T) {
	var stdout, stderr bytes.Buffer
	loadErr := errors.New("invalid project")
	commands := &cli{loadErr: loadErr}
	commands.Doctor = doctorcmd.New(doctorcmd.Deps{
		Root:       "repo",
		ConfigPath: testConfigPath,
		LoadErr:    loadErr,
		Stdout:     &stdout,
		SetResult:  func(code int) { commands.result = code },
		Getenv:     func(string) string { return "" },
		LookupEnv:  func(string) (string, bool) { return "", false },
	})

	code := run([]string{cmdDoctor}, commands, &stdout, &stderr)

	if code != 4 || stderr.Len() != 0 || !strings.Contains(stdout.String(), "FAIL  config     invalid project") {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q, want doctor's own report and exit 4", code, &stdout, &stderr)
	}
}

func TestRunVersion_ignoresLoadFailure(t *testing.T) {
	var stdout, stderr bytes.Buffer
	commands := &cli{
		loadErr: errors.New("invalid project"),
		Version: versioncmd.New(versioncmd.Deps{Stdout: &stdout}),
	}

	code := run([]string{"version"}, commands, &stdout, &stderr)

	if code == 0 && stdout.Len() > 0 && stderr.Len() == 0 {
		return
	}
	if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "determine wat module version") {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q, want the version command's result", code, &stdout, &stderr)
	}
}

func TestRunDoctor_noWorkingDirectory(t *testing.T) {
	var stdout, stderr bytes.Buffer
	loadErr := errors.New("getwd: boom")
	commands := &cli{
		loadErr: loadErr,
		Doctor:  doctorcmd.New(doctorcmd.Deps{LoadErr: loadErr, Stdout: &stdout}),
	}

	code := run([]string{cmdDoctor}, commands, &stdout, &stderr)

	if code != 1 || stdout.Len() != 0 || stderr.String() != "wat: error: getwd: boom\n" {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q, want only the getwd error", code, &stdout, &stderr)
	}
}
