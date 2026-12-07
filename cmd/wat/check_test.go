package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/checkrun"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
)

const (
	demoModuleName = "demo"
)

// The check behavior is covered in the checkrun package; these tests cover
// what the command layer adds: flag parsing, help and the exit-code mapping.
func TestRunCheck_exitCodes(t *testing.T) {
	mods := []modules.Module{{Name: demoModuleName, Checks: []checksapi.Check{
		checksapi.Plain("clean", "", func(context.Context, *checksapi.Repo) error { return nil }),
		checksapi.Plain("dirty", "", func(_ context.Context, repo *checksapi.Repo) error {
			repo.Fail("x.md:2", "broken")
			return nil
		}),
	}}}

	for _, tt := range runCheckExitCodesCases {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{}
			if tt.config != "" {
				files["demo.toml"] = tt.config
			}
			root := hooktest.Project(t, files)

			prevStdout, prevStderr, prevDeps := stdout, stderr, watCheckDepsFn
			var outBuf, errBuf bytes.Buffer
			stdout, stderr = &outBuf, &errBuf
			watCheckDepsFn = func() checkrun.Deps {
				d := checkrun.Deps{Project: project.DefaultDeps(), Config: config.DefaultDeps(), Modules: mods, Stdout: stdout, Stderr: stderr}
				d.Project.Getenv = func(key string) string {
					if key == project.ProjectDirEnv {
						return root
					}
					return ""
				}
				return d
			}
			t.Cleanup(func() { stdout, stderr, watCheckDepsFn = prevStdout, prevStderr, prevDeps })

			code := run(append([]string{"check"}, tt.args...))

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
	{name: "clean", config: "[checks.clean]\nenabled = true\n", wantCode: exitOK},
	{
		name:       "findings",
		config:     "[checks.dirty]\nenabled = true\n",
		wantCode:   exitUsage,
		wantStdout: "demo/dirty: x.md:2: broken\n",
	},
	{
		name:       "invalid usage",
		config:     "[checks.clean]\nenabled = true\n",
		args:       []string{"demo/nope"},
		wantCode:   exitUsage,
		wantStderr: `module "demo" has no check "nope"`,
	},
	{
		name:       "invalid configuration",
		config:     "[checks.nope]\nenabled = true\n",
		wantCode:   exitRuntimeFailure,
		wantStderr: `module "demo" has no check "nope"`,
	},
	{
		name:       "unknown flag",
		args:       []string{"-x"},
		wantCode:   exitUsage,
		wantStderr: "wat check:",
	},
}

func TestRunCheck_help(t *testing.T) {
	assertCommandHelp(t, "check", "wat check", "wat check [module | module/check ...]", "Exit codes")
}
