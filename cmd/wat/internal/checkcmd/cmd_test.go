package checkcmd

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/cli"
)

const (
	exitOK = 0

	alphaAll  = "alpha.*"
	alphaFail = "alpha.fail"
	betaAll   = "beta.*"

	betaFailed = "beta.fail: a.md:1: bad\nbeta.fail: worse\n"
)

func passing(module string) checks.Check {
	return checks.New(module, "pass", "", func(context.Context, *checks.Repo) error { return nil })
}

func failing(module string) checks.Check {
	return checks.New(module, "fail", "", func(_ context.Context, repo *checks.Repo) error {
		repo.Fail("a.md:1", "bad")
		repo.Fail("", "worse")
		return nil
	})
}

func erroring(module string) checks.Check {
	return checks.New(module, "error", "", func(_ context.Context, repo *checks.Repo) error {
		repo.Fail("partial", "seen before the error")
		return errors.New("disk on fire")
	})
}

func setup(t *testing.T, checks ...checks.Check) (Deps, *bytes.Buffer) {
	t.Helper()
	var out bytes.Buffer
	deps := Deps{Root: t.TempDir(), Checks: checks, Stdout: &out}
	return deps, &out
}

func TestCmd_Run(t *testing.T) {
	for _, tt := range runCases {
		t.Run(tt.name, func(t *testing.T) {
			deps, out := setup(t, tt.checks...)
			var code int
			deps.SetResult = func(result int) { code = result }

			cmd := New(deps)
			cmd.Selectors = tt.args

			err := cmd.Run()

			if code != tt.wantCode {
				t.Fatalf("result code = %d, want %d; error = %v, stdout = %q", code, tt.wantCode, err, out)
			}
			if out.String() != tt.wantOut {
				t.Errorf("stdout = %q, want %q", out, tt.wantOut)
			}
			if tt.wantErr == nil && err != nil {
				t.Errorf("error = %v, want nil", err)
			}
			for _, want := range tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Errorf("error = %v, want it to contain %q", err, want)
				}
			}
		})
	}
}

type runCase struct {
	name     string
	checks   []checks.Check
	args     []string
	wantCode int
	wantOut  string
	wantErr  []string
}

var alpha = []checks.Check{passing("alpha"), failing("alpha")}

var runCases = []runCase{
	{
		name:     "no checks",
		wantCode: exitOK,
	},
	{
		name:     "passing checks only",
		checks:   []checks.Check{passing("alpha")},
		wantCode: exitOK,
	},
	{
		name:     "findings exit 1 and print module.check: where: message",
		checks:   []checks.Check{passing("beta"), failing("beta")},
		wantCode: cli.ExitFailure,
		wantOut:  betaFailed,
	},
	{
		name:    "check errors keep their findings and allow later checks to run",
		checks:  []checks.Check{failing("alpha"), erroring("alpha"), erroring("beta"), failing("beta")},
		wantOut: "alpha.fail: a.md:1: bad\nalpha.fail: worse\nalpha.error: partial: seen before the error\nbeta.error: partial: seen before the error\nbeta.fail: a.md:1: bad\nbeta.fail: worse\n",
		wantErr: []string{"alpha.error: could not check: disk on fire", "beta.error: could not check: disk on fire"},
	},
	{
		name:     "module.* runs only that module's checks",
		checks:   []checks.Check{failing("alpha"), passing("beta"), failing("beta")},
		args:     []string{betaAll},
		wantCode: cli.ExitFailure,
		wantOut:  betaFailed,
	},
	{
		name:     "check argument runs one check",
		checks:   []checks.Check{failing("alpha"), erroring("alpha")},
		args:     []string{alphaFail},
		wantCode: cli.ExitFailure,
		wantOut:  "alpha.fail: a.md:1: bad\nalpha.fail: worse\n",
	},
	{
		name:     "a check selected more than once runs once",
		checks:   []checks.Check{passing("beta"), failing("beta")},
		args:     []string{betaAll, "beta.fail", "beta.fail"},
		wantCode: cli.ExitFailure,
		wantOut:  betaFailed,
	},
	{
		name:    "unknown module",
		checks:  alpha,
		args:    []string{"nope.*"},
		wantErr: []string{`no enabled check matches "nope.*"`},
	},
	{
		name:    "module name alone",
		checks:  alpha,
		args:    []string{"alpha"},
		wantErr: []string{`no enabled check matches "alpha"`},
	},
	{
		name:    "a module without enabled checks matches nothing",
		args:    []string{alphaAll},
		wantErr: []string{`no enabled check matches "alpha.*"`},
	},
	{
		name:    "unknown check",
		checks:  alpha,
		args:    []string{"alpha.nope"},
		wantErr: []string{`no enabled check matches "alpha.nope"`},
	},
	{
		name:    "a bad argument runs nothing",
		checks:  alpha,
		args:    []string{alphaFail, "nope.*"},
		wantErr: []string{`no enabled check matches "nope.*"`},
	},
	{
		name:    "a wildcard stands only for a whole check name",
		checks:  alpha,
		args:    []string{"alpha.f*"},
		wantErr: []string{`no enabled check matches "alpha.f*"`},
	},
	{
		name:    "a bare wildcard",
		checks:  alpha,
		args:    []string{"*"},
		wantErr: []string{`no enabled check matches "*"`},
	},
}

func TestCmd_Run_stdinCheckRunsOnlyWhenSelected(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantOut string
	}{
		{name: "no arguments", wantOut: betaFailed},
		{name: "another check", args: []string{betaAll}, wantOut: betaFailed},
		{name: "by name", args: []string{"alpha.input"}, wantOut: "alpha.input: typed\n"},
		{name: "by module", args: []string{alphaAll}, wantOut: "alpha.input: typed\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := checks.New("alpha", "input", "", func(_ context.Context, repo *checks.Repo) error {
				data, err := io.ReadAll(repo.Stdin)
				repo.Fail("", string(data))
				return err
			})
			input.ReadsStdin = true
			deps, out := setup(t, input, failing("beta"))
			deps.Stdin = strings.NewReader("typed")
			deps.SetResult = func(int) {}
			cmd := New(deps)
			cmd.Selectors = tt.args

			if err := cmd.Run(); err != nil || out.String() != tt.wantOut {
				t.Fatalf("Run = %v, stdout = %q, want %q", err, out, tt.wantOut)
			}
		})
	}
}

func TestCmd_Run_passesRootToChecks(t *testing.T) {
	var gotRoot string
	deps, _ := setup(t, checks.New("alpha", "root", "", func(_ context.Context, repo *checks.Repo) error {
		gotRoot = repo.Root
		return nil
	}))

	if err := New(deps).Run(); err != nil {
		t.Fatalf("Run = %v", err)
	}
	if gotRoot != deps.Root {
		t.Fatalf("Repo.Root = %q, want %q", gotRoot, deps.Root)
	}
}
