package main

import (
	"context"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/setting"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const (
	demoModuleName = "demo"
	// dirtyOff leaves only the clean check of the demo module on.
	dirtyOff = `{"demo": {"dirty": {"enabled": false}}}`
)

// The check behavior is covered in the checkrun package; these tests cover
// what the command layer adds: flag parsing, help and the exit-code mapping.
func TestRunCheck_exitCodes(t *testing.T) {
	mods := []hooktest.Module{{Name: demoModuleName, Checks: func(src setting.Source) []checksapi.Check {
		return []checksapi.Check{
			checksapi.Plain(src, "clean", "", func(context.Context, *checksapi.Repo) error { return nil }),
			checksapi.Plain(src, "dirty", "", func(_ context.Context, repo *checksapi.Repo) error {
				repo.Fail("x.md:2", "broken")
				return nil
			}),
		}
	}}}

	for _, tt := range runCheckExitCodesCases {
		t.Run(tt.name, func(t *testing.T) {
			root := hooktest.Project(t, tt.config)

			outBuf, errBuf := captureStreams(t)
			commands := fixtureCLI(root, hooktest.Build(hooktest.Agents(), mods...))

			code := run(append([]string{cmdCheck}, tt.args...), commands)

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
	wantStderr string // substring; empty means stderr must be empty
}

var runCheckExitCodesCases = []runCheckExitCodesCase{
	{name: "clean", config: dirtyOff, wantCode: exitOK},
	{
		name:       "findings",
		config:     `{"demo": {"clean": {"enabled": false}}}`,
		wantCode:   exitUsage,
		wantStdout: "demo/dirty: x.md:2: broken\n",
	},
	{
		name:       "invalid usage",
		config:     dirtyOff,
		args:       []string{"demo/nope"},
		wantCode:   exitUsage,
		wantStderr: `module "demo" has no check "nope"`,
	},
	{
		name:       "invalid configuration",
		config:     `{"demo": {"nope": {"enabled": true}}}`,
		wantCode:   exitRuntimeFailure,
		wantStderr: `module "demo" has no check "nope"`,
	},
	{
		name:       unknownFlag,
		args:       []string{"-x"},
		wantCode:   exitUsage,
		wantStderr: "wat: error: unknown flag -x",
	},
}
