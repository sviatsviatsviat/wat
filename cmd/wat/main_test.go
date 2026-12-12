package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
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
