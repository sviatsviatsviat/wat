package main

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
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

func TestNewCLI_everyCommandLoadsTheProjectOnceAndVersionNone(t *testing.T) {
	root := hooktest.Project(t, `{"files": {"size": {"max-kib": 1}}, "dependencies": {"hooks": {"commands": ["^x"]}}}`)
	locate := project.DefaultDeps()
	locate.Getenv = func(string) string { return root }
	// Each load reads .wat.json and then registers the modules once.
	loads := 0
	load := loader{location: locate, build: func(cfg settings.Config) *modules.Registry { loads++; return compiledModules(cfg) }}
	if newCLI(load); loads != 0 {
		t.Fatalf("newCLI loaded the project %d times, want it left to the commands", loads)
	}

	outBuf, _ := captureStreams(t)
	// Rebuild the commands now that the streams are captured.
	commands := newCLI(load)
	tests := []struct {
		args      []string
		wantLoads int
	}{
		{args: []string{"version"}, wantLoads: 0},
		{args: []string{"check", "files"}, wantLoads: 1},
		{args: []string{"doctor"}, wantLoads: 1},
		{args: []string{"hook", "--agent", "claude", "--event", "NoSuchEvent"}, wantLoads: 1},
	}
	for _, tt := range tests {
		loads = 0
		outBuf.Reset()
		run(tt.args, commands)
		if loads != tt.wantLoads {
			t.Errorf("wat %s loaded the project %d times, want %d", strings.Join(tt.args, " "), loads, tt.wantLoads)
		}
	}
}
