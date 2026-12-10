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
	rootUsage   = "Usage: wat <command>"
)

func TestRun_invalidUsage(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{name: "no arguments", want: []string{"wat: expected one of", rootUsage}},
		{name: "unknown command", args: []string{unknownName}, want: []string{"wat: unexpected argument nosuch", rootUsage}},
		{name: "help command", args: []string{"help"}, want: []string{"wat: unexpected argument help"}},
		{name: "root version flag", args: []string{"--version"}, want: []string{"wat: unknown flag --version", rootUsage}},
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
