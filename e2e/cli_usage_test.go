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
	flagHelp    = "--help"
	cmdHook     = "hook"
	cmdVersion  = "version"
	errNoWatDir = "no .wat/ directory found"
	flagAgent   = "--agent"
)

func TestWat_usage(t *testing.T) {
	binary := buildWat(t)

	for _, tt := range usageCases {
		t.Run(tt.name, func(t *testing.T) {
			runUsageCase(t, binary, tt)
		})
	}
}

type usageCase struct {
	name         string
	args         []string
	wantErr      bool
	wantCode     int
	wantOutput   string
	wantOnStdout bool
	emptyWorkDir bool
}

var usageCases = []usageCase{
	{
		name:       "help",
		args:       []string{flagHelp},
		wantOutput: "Commands:",
	},
	{
		name:       "help_lists_commands",
		args:       []string{flagHelp},
		wantOutput: "doctor",
	},
	{
		name:       "help_lists_version",
		args:       []string{"-h"},
		wantOutput: cmdVersion,
	},
	{
		name:       "version_help",
		args:       []string{cmdVersion, "-h"},
		wantOutput: "module version",
	},
	{
		name:       "no_args",
		args:       nil,
		wantErr:    true,
		wantCode:   1,
		wantOutput: "Usage:",
	},
	{
		name:       "unknown_command",
		args:       []string{"nosuchcommand"},
		wantErr:    true,
		wantCode:   1,
		wantOutput: "unexpected argument",
	},
	{
		name:       "help_lists_hook",
		args:       []string{flagHelp},
		wantOutput: cmdHook,
	},
	{
		name:       "subcommand_help",
		args:       []string{cmdHook, flagHelp},
		wantOutput: "--fail-closed",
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
		name:       "test_is_gone",
		args:       []string{"test"},
		wantErr:    true,
		wantCode:   1,
		wantOutput: "unexpected argument",
	},
	{
		name:         "hook_without_project",
		args:         []string{cmdHook, flagAgent, agentClaude, flagEvent, stopEvent},
		wantErr:      true,
		wantCode:     1,
		wantOutput:   errNoWatDir,
		emptyWorkDir: true,
	},
	{
		name:         "install_without_project",
		args:         []string{"install"},
		wantErr:      true,
		wantCode:     3,
		wantOutput:   errNoWatDir,
		emptyWorkDir: true,
	},
	{
		name:         "doctor_without_project",
		args:         []string{"doctor"},
		wantErr:      true,
		wantCode:     4,
		wantOutput:   errNoWatDir,
		wantOnStdout: true,
		emptyWorkDir: true,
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
	if tt.emptyWorkDir {
		cmd.Dir = t.TempDir()
		cmd.Env = append(cmd.Environ(), "WAT_PROJECT_DIR=")
	}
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
	stream, got := "stderr", stderr.String()
	if tt.wantOnStdout {
		stream, got = "stdout", stdout.String()
	}
	if !strings.Contains(got, tt.wantOutput) {
		t.Fatalf("%s missing %q:\n%s", stream, tt.wantOutput, got)
	}
}

func TestWat_version(t *testing.T) {
	binary := buildWat(t)

	for _, args := range [][]string{{cmdVersion}, {"--version"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			cmd := exec.Command(binary, args...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			err := cmd.Run()
			if err != nil {
				t.Fatalf("unexpected error: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
			}
			got := strings.TrimSpace(stdout.String())
			if got != "v0.0.0-e2e-000000000000" {
				t.Fatalf("stdout = %q, want %q", got, "v0.0.0-e2e-000000000000")
			}
			if stderr.Len() != 0 {
				t.Fatalf("stderr = %q, want empty", stderr.String())
			}
		})
	}
}
