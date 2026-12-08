package main

import (
	"strings"
	"testing"
)

const (
	cmdCheck    = "check"
	cmdDoctor   = "doctor"
	cmdHook     = "hook"
	cmdVersion  = "version"
	unknownName = "nosuch"
	unknownFlag = "unknown flag"
)

func TestRun_rootHelp(t *testing.T) {
	for _, flag := range []string{"-h", "--help"} {
		t.Run(flag, func(t *testing.T) {
			out, errOut := captureStreams(t)
			if code := run([]string{flag}); code != exitOK {
				t.Fatalf("exit = %d, want %d", code, exitOK)
			}
			for _, want := range []string{"Commands:", cmdInit, cmdInstall, cmdHook, cmdCheck, cmdDoctor, cmdVersion, "Exit codes:", "WAT_PROJECT_DIR"} {
				if !strings.Contains(out.String(), want) {
					t.Errorf("stdout missing %q:\n%s", want, out.String())
				}
			}
			if errOut.Len() != 0 {
				t.Errorf("stderr = %q, want empty", errOut.String())
			}
		})
	}
}

func TestRun_everyCommandHasHelp(t *testing.T) {
	for _, command := range []string{cmdInit, cmdInstall, cmdHook, cmdCheck, cmdDoctor, cmdVersion} {
		t.Run(command, func(t *testing.T) {
			assertCommandHelp(t, command, "Usage: wat "+command)
		})
	}
}

func TestRun_invalidUsage(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{name: "no arguments", want: []string{"wat: expected one of", "Usage: wat <command>"}},
		{name: "unknown command", args: []string{unknownName}, want: []string{"wat: unexpected argument nosuch", "Usage: wat <command>"}},
		{name: "help command", args: []string{"help"}, want: []string{"wat: unexpected argument help"}},
		{name: "single-dash version", args: []string{"-version"}, want: []string{"wat: unknown flag -v"}},
		{name: unknownFlag, args: []string{cmdCheck, "--nosuch"}, want: []string{"wat check: unknown flag --nosuch", "Usage: wat check"}},
		{name: "extra argument", args: []string{cmdInit, "a", "b"}, want: []string{"wat init: unexpected argument b", "Usage: wat init"}},
		{name: "argument to a command without any", args: []string{cmdDoctor, "x"}, want: []string{"wat doctor: unexpected argument x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, errOut := captureStreams(t)
			if code := run(tt.args); code != exitUsage {
				t.Fatalf("exit = %d, want %d", code, exitUsage)
			}
			for _, want := range tt.want {
				if !strings.Contains(errOut.String(), want) {
					t.Errorf("stderr missing %q:\n%s", want, errOut.String())
				}
			}
			if out.Len() != 0 {
				t.Errorf("stdout = %q, want empty", out.String())
			}
		})
	}
}
