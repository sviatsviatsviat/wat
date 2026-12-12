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
		{name: "extra argument", args: []string{cmdInit, "a", "b"}, want: "wat: error: unexpected argument b"},
		{name: "argument to a command without any", args: []string{cmdDoctor, "x"}, want: "wat: error: unexpected argument x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, errOut := captureStreams(t)
			if code := run(tt.args, &cli{}); code != exitUsage {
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
