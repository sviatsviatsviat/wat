package e2e_test

import (
	"bytes"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

const (
	stopEvent = "Stop"
)

const (
	flagHelp   = "--help"
	cmdHook    = "hook"
	cmdCheck   = "check"
	cmdDoctor  = "doctor"
	cmdInit    = "init"
	cmdInstall = "install"
	cmdVersion = "version"
	flagAgent  = "--agent"
)

func TestWat_usage(t *testing.T) {
	binary := buildWat(t)

	for _, tt := range usageCases {
		t.Run(tt.name, func(t *testing.T) {
			runUsageCase(t, binary, tt)
		})
	}
}

func TestWat_help(t *testing.T) {
	binary := buildWat(t)

	tests := []struct {
		name string
		args []string
		want []string
	}{
		{name: "root --help", args: []string{flagHelp}, want: []string{"Commands:", cmdInit, cmdInstall, cmdHook, cmdCheck, cmdDoctor, cmdVersion, "Exit codes:", "current directory"}},
		{name: "root -h", args: []string{"-h"}, want: []string{"Commands:", cmdVersion}},
		{name: cmdInit, args: []string{cmdInit, "-h"}, want: []string{"Usage: wat init", ".wat.json"}},
		{name: cmdInstall, args: []string{cmdInstall, "-h"}, want: []string{"Usage: wat install"}},
		{name: cmdHook, args: []string{cmdHook, "-h"}, want: []string{"Usage: wat hook", flagAgent, flagEvent, "both are required"}},
		{name: cmdCheck, args: []string{cmdCheck, "-h"}, want: []string{"Usage: wat check [<module.check | module.*> ...]", "--base", "Exit codes"}},
		{name: cmdDoctor, args: []string{cmdDoctor, "-h"}, want: []string{"Usage: wat doctor"}},
		{name: cmdVersion, args: []string{cmdVersion, "-h"}, want: []string{"Usage: wat version", "module version"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(binary, tt.args...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			if err := cmd.Run(); err != nil {
				t.Fatalf("unexpected error: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
			}
			for _, want := range tt.want {
				if !strings.Contains(stdout.String(), want) {
					t.Errorf("stdout missing %q:\n%s", want, stdout.String())
				}
			}
			if stderr.Len() != 0 {
				t.Errorf("stderr = %q, want empty", stderr.String())
			}
		})
	}
}

type usageCase struct {
	name       string
	args       []string
	wantErr    bool
	wantCode   int
	wantOutput string
}

var usageCases = []usageCase{
	{
		name:       "no_args",
		args:       nil,
		wantErr:    true,
		wantCode:   1,
		wantOutput: "expected one of",
	},
	{
		name:       "unknown_command",
		args:       []string{"nosuchcommand"},
		wantErr:    true,
		wantCode:   1,
		wantOutput: "unexpected argument",
	},
	{
		name:       "help_command_is_gone",
		args:       []string{"help", cmdHook},
		wantErr:    true,
		wantCode:   1,
		wantOutput: "unexpected argument help",
	},
	{
		name:       "single_dash_long_flag",
		args:       []string{cmdHook, "-agent", agentClaude},
		wantErr:    true,
		wantCode:   1,
		wantOutput: "unknown flag",
	},
	{
		name:       "fail_closed_is_gone",
		args:       []string{cmdHook, flagAgent, agentClaude, flagEvent, stopEvent, "--fail-closed"},
		wantErr:    true,
		wantCode:   1,
		wantOutput: "unknown flag --fail-closed",
	},
	{
		name:       "test_is_gone",
		args:       []string{"test"},
		wantErr:    true,
		wantCode:   1,
		wantOutput: "unexpected argument",
	},
	{
		name:       "invalid_agent",
		args:       []string{cmdHook, flagAgent, "nosuch", flagEvent, stopEvent},
		wantErr:    true,
		wantCode:   1,
		wantOutput: "unknown agent dialect",
	},
}

func runUsageCase(t *testing.T, binary string, tt usageCase) {
	t.Helper()
	cmd := exec.Command(binary, tt.args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if !tt.wantErr {
		if err != nil {
			t.Fatalf("unexpected error: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
		}
		if !strings.Contains(stdout.String(), tt.wantOutput) {
			t.Fatalf("stdout missing %q:\n%s", tt.wantOutput, stdout.String())
		}
		return
	}
	if err == nil {
		t.Fatal("expected non-zero exit")
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("expected exit error, got %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
	}
	if code := exitErr.ExitCode(); code != tt.wantCode {
		t.Fatalf("exit code = %d, want %d\nstdout:\n%s\nstderr:\n%s", code, tt.wantCode, stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), tt.wantOutput) {
		t.Fatalf("stderr missing %q:\n%s", tt.wantOutput, stderr.String())
	}
}

func TestWat_version(t *testing.T) {
	binary := buildWat(t)

	cmd := exec.Command(binary, cmdVersion)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		t.Fatalf("unexpected error: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
	}
	got := strings.TrimSpace(stdout.String())
	if !strings.HasPrefix(got, "v") {
		t.Fatalf("stdout = %q, want a version", got)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}
