package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/checkrun"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/module"
)

// The check behavior is covered in the checkrun package; these tests cover
// what the command layer adds: flag parsing, help and the exit-code mapping.
func TestRunCheck_exitCodes(t *testing.T) {
	mods := []module.Module{{Name: "demo", Checks: []module.Check{
		{Name: "clean", Run: func(context.Context, *module.Repo) error { return nil }},
		{Name: "dirty", Run: func(_ context.Context, repo *module.Repo) error {
			repo.Fail("x.md:2", "broken")
			return nil
		}},
	}}}

	tests := []struct {
		name       string
		config     string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string // substring; empty means stderr must be empty
	}{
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
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.MkdirAll(filepath.Join(root, ".wat"), 0o755); err != nil {
				t.Fatal(err)
			}
			if tt.config != "" {
				if err := os.WriteFile(filepath.Join(root, ".wat", "demo.toml"), []byte(tt.config), 0o600); err != nil {
					t.Fatal(err)
				}
			}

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

func TestRunCheck_help(t *testing.T) {
	prevStdout, prevStderr := stdout, stderr
	var outBuf, errBuf bytes.Buffer
	stdout, stderr = &outBuf, &errBuf
	t.Cleanup(func() { stdout, stderr = prevStdout, prevStderr })

	code := run([]string{"check", "-h"})
	if code != exitOK {
		t.Fatalf("exit = %d, want %d", code, exitOK)
	}
	for _, want := range []string{"wat check", "wat check [module | module/check ...]", "Exit codes"} {
		if !strings.Contains(outBuf.String(), want) {
			t.Errorf("stdout missing %q:\n%s", want, outBuf.String())
		}
	}
	if errBuf.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", errBuf.String())
	}
}
