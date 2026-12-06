package checkrun

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/module"
)

// order records the checks that ran, in run order.
type order struct{ ran []string }

func (o *order) check(name string, f func(*module.Repo) error) module.Check {
	return module.Check{Name: name, Run: func(_ context.Context, repo *module.Repo) error {
		o.ran = append(o.ran, name)
		if f == nil {
			return nil
		}
		return f(repo)
	}}
}

func fixture(o *order) []module.Module {
	failing := func(repo *module.Repo) error {
		repo.Fail("a.md:1", "bad")
		repo.Fail("", "worse")
		return nil
	}
	erroring := func(repo *module.Repo) error {
		repo.Fail("partial", "seen before the error")
		return errors.New("disk on fire")
	}
	return []module.Module{
		{Name: "alpha", Checks: []module.Check{o.check("pass", nil), o.check("fail", failing), o.check("error", erroring)}},
		{Name: "beta", Checks: []module.Check{o.check("pass", nil), o.check("fail", failing)}},
		{Name: "gamma", Checks: []module.Check{o.check("pass", nil)}},
	}
}

const allChecks = "[checks.pass]\nenabled = true\n[checks.fail]\nenabled = true\n[checks.error]\nenabled = true\n"

func setup(t *testing.T, files map[string]string, mods []module.Module) (Deps, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	root := t.TempDir()
	watDir := project.Dir(root)
	if err := os.MkdirAll(watDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(watDir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	deps := Deps{
		Project: project.DefaultDeps(),
		Config:  config.DefaultDeps(),
		Modules: mods,
		Stdout:  &out,
		Stderr:  &errOut,
	}
	deps.Project.Getenv = func(key string) string {
		if key == project.ProjectDirEnv {
			return root
		}
		return ""
	}
	return deps, &out, &errOut
}

func TestRun(t *testing.T) {
	tests := []struct {
		name     string
		files    map[string]string
		args     []string
		wantCode int
		wantOut  string
		wantErr  []string // substrings of stderr; nil means stderr is empty
		wantRan  []string
	}{
		{
			name:     "no modules enabled",
			files:    map[string]string{},
			wantCode: ExitOK,
		},
		{
			name:     "passing checks only",
			files:    map[string]string{"gamma.toml": "[checks.pass]\nenabled = true\n"},
			wantCode: ExitOK,
			wantRan:  []string{"pass"},
		},
		{
			name:     "findings exit 1 and print module/check: where: message",
			files:    map[string]string{"beta.toml": "[checks.pass]\nenabled = true\n[checks.fail]\nenabled = true\n"},
			wantCode: ExitFindings,
			wantOut:  "beta/fail: a.md:1: bad\nbeta/fail: worse\n",
			wantRan:  []string{"pass", "fail"},
		},
		{
			name:     "a check error exits 3, keeps its findings and does not stop later checks",
			files:    map[string]string{"alpha.toml": allChecks, "beta.toml": "[checks.fail]\nenabled = true\n"},
			wantCode: ExitError,
			wantOut:  "alpha/fail: a.md:1: bad\nalpha/fail: worse\nalpha/error: partial: seen before the error\nbeta/fail: a.md:1: bad\nbeta/fail: worse\n",
			wantErr:  []string{"alpha/error: could not check: disk on fire"},
			wantRan:  []string{"pass", "fail", "error", "fail"},
		},
		{
			name:     "disabled checks do not run",
			files:    map[string]string{"alpha.toml": "[checks.pass]\nenabled = true\n[checks.fail]\nenabled = false\n"},
			wantCode: ExitOK,
			wantRan:  []string{"pass"},
		},
		{
			name:     "module argument runs that module's enabled checks",
			files:    map[string]string{"alpha.toml": "[checks.pass]\nenabled = true\n", "gamma.toml": "[checks.pass]\nenabled = true\n"},
			args:     []string{"gamma"},
			wantCode: ExitOK,
			wantRan:  []string{"pass"},
		},
		{
			name:     "check argument runs one check",
			files:    map[string]string{"alpha.toml": allChecks},
			args:     []string{"alpha/fail"},
			wantCode: ExitFindings,
			wantOut:  "alpha/fail: a.md:1: bad\nalpha/fail: worse\n",
			wantRan:  []string{"fail"},
		},
		{
			name:     "argument order does not change run order and duplicates run once",
			files:    map[string]string{"alpha.toml": allChecks, "gamma.toml": "[checks.pass]\nenabled = true\n"},
			args:     []string{"gamma", "alpha/fail", "alpha/pass", "alpha/pass", "gamma/pass"},
			wantCode: ExitFindings,
			wantOut:  "alpha/fail: a.md:1: bad\nalpha/fail: worse\n",
			wantRan:  []string{"pass", "fail", "pass"},
		},
		{
			name:     "unknown module",
			files:    map[string]string{},
			args:     []string{"nope"},
			wantCode: ExitUsage,
			wantErr:  []string{`unknown module "nope"`},
		},
		{
			name:     "module without a config file",
			files:    map[string]string{},
			args:     []string{"alpha"},
			wantCode: ExitUsage,
			wantErr:  []string{`module "alpha" is not enabled`, ".wat/alpha.toml"},
		},
		{
			name:     "unknown check",
			files:    map[string]string{"alpha.toml": allChecks},
			args:     []string{"alpha/nope"},
			wantCode: ExitUsage,
			wantErr:  []string{`module "alpha" has no check "nope"`},
		},
		{
			name:     "disabled check",
			files:    map[string]string{"alpha.toml": "[checks.pass]\nenabled = true\n"},
			args:     []string{"alpha/fail"},
			wantCode: ExitUsage,
			wantErr:  []string{"check alpha/fail is not enabled"},
		},
		{
			name:     "a bad argument runs nothing",
			files:    map[string]string{"alpha.toml": allChecks},
			args:     []string{"alpha/pass", "nope"},
			wantCode: ExitUsage,
			wantErr:  []string{`unknown module "nope"`},
		},
		{
			name:     "malformed argument",
			files:    map[string]string{"alpha.toml": allChecks},
			args:     []string{"alpha/"},
			wantCode: ExitUsage,
			wantErr:  []string{`invalid argument "alpha/"`},
		},
		{
			name:     "too many path parts",
			files:    map[string]string{"alpha.toml": allChecks},
			args:     []string{"alpha/fail/x"},
			wantCode: ExitUsage,
			wantErr:  []string{`invalid argument "alpha/fail/x"`},
		},
		{
			name:     "configuration naming an unknown module",
			files:    map[string]string{"nope.toml": ""},
			wantCode: ExitError,
			wantErr:  []string{"wat check:", `no module named "nope"`},
		},
		{
			name:     "configuration naming an unknown check",
			files:    map[string]string{"alpha.toml": "[checks.nope]\nenabled = true\n"},
			wantCode: ExitError,
			wantErr:  []string{`module "alpha" has no check "nope"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := &order{}
			deps, out, errOut := setup(t, tt.files, fixture(o))

			code := Run(context.Background(), tt.args, deps)

			if code != tt.wantCode {
				t.Fatalf("exit = %d, want %d\nstdout:\n%s\nstderr:\n%s", code, tt.wantCode, out, errOut)
			}
			if out.String() != tt.wantOut {
				t.Errorf("stdout = %q, want %q", out, tt.wantOut)
			}
			if tt.wantErr == nil && errOut.Len() != 0 {
				t.Errorf("stderr = %q, want empty", errOut)
			}
			for _, want := range tt.wantErr {
				if !strings.Contains(errOut.String(), want) {
					t.Errorf("stderr = %q, want it to contain %q", errOut, want)
				}
			}
			if strings.Join(o.ran, " ") != strings.Join(tt.wantRan, " ") {
				t.Errorf("ran = %v, want %v", o.ran, tt.wantRan)
			}
		})
	}
}

func TestRun_passesRootToChecks(t *testing.T) {
	var gotRoot string
	mods := []module.Module{{Name: "alpha", Checks: []module.Check{{Name: "root", Run: func(_ context.Context, repo *module.Repo) error {
		gotRoot = repo.Root
		return nil
	}}}}}
	deps, _, errOut := setup(t, map[string]string{"alpha.toml": "[checks.root]\nenabled = true\n"}, mods)
	root := deps.Project.Getenv(project.ProjectDirEnv)

	if code := Run(context.Background(), nil, deps); code != ExitOK {
		t.Fatalf("exit = %d, stderr %q", code, errOut)
	}
	if gotRoot != root {
		t.Fatalf("Repo.Root = %q, want %q", gotRoot, root)
	}
}

func TestRun_noProject(t *testing.T) {
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	deps := Deps{Project: project.DefaultDeps(), Config: config.DefaultDeps(), Stdout: &out, Stderr: &errOut}
	deps.Project.Getenv = func(string) string { return dir }

	code := Run(context.Background(), nil, deps)
	if code != ExitError {
		t.Fatalf("exit = %d, want %d", code, ExitError)
	}
	if out.Len() != 0 || !strings.Contains(errOut.String(), ".wat") {
		t.Fatalf("stdout %q, stderr %q", out.String(), errOut.String())
	}
}
