package checkcmd

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/core"
)

const (
	exitOK = 0

	alphaAll  = "alpha.*"
	alphaFail = "alpha.fail"

	betaFailed = "beta.fail: a.md:1: bad\nbeta.fail: worse\n"
)

func passing(module string) checksapi.Check {
	return checksapi.New(module, "pass", "", func(context.Context, *checksapi.Repo) error { return nil })
}

func failing(module string) checksapi.Check {
	return checksapi.New(module, "fail", "", func(_ context.Context, repo *checksapi.Repo) error {
		repo.Fail("a.md:1", "bad")
		repo.Fail("", "worse")
		return nil
	})
}

func erroring(module string) checksapi.Check {
	return checksapi.New(module, "error", "", func(_ context.Context, repo *checksapi.Repo) error {
		repo.Fail("partial", "seen before the error")
		return errors.New("disk on fire")
	})
}

func setup(t *testing.T, checks ...checksapi.Check) (Deps, *bytes.Buffer) {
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
	checks   []checksapi.Check
	args     []string
	wantCode int
	wantOut  string
	wantErr  []string
}

var alpha = []checksapi.Check{passing("alpha"), failing("alpha")}

var runCases = []runCase{
	{
		name:     "no checks",
		wantCode: exitOK,
	},
	{
		name:     "passing checks only",
		checks:   []checksapi.Check{passing("alpha")},
		wantCode: exitOK,
	},
	{
		name:     "findings exit 1 and print module.check: where: message",
		checks:   []checksapi.Check{passing("beta"), failing("beta")},
		wantCode: core.ExitFailure,
		wantOut:  betaFailed,
	},
	{
		name:    "check errors keep their findings and allow later checks to run",
		checks:  []checksapi.Check{failing("alpha"), erroring("alpha"), erroring("beta"), failing("beta")},
		wantOut: "alpha.fail: a.md:1: bad\nalpha.fail: worse\nalpha.error: partial: seen before the error\nbeta.error: partial: seen before the error\nbeta.fail: a.md:1: bad\nbeta.fail: worse\n",
		wantErr: []string{"alpha.error: could not check: disk on fire", "beta.error: could not check: disk on fire"},
	},
	{
		name:     "module.* runs only that module's checks",
		checks:   []checksapi.Check{failing("alpha"), passing("beta"), failing("beta")},
		args:     []string{"beta.*"},
		wantCode: core.ExitFailure,
		wantOut:  betaFailed,
	},
	{
		name:     "check argument runs one check",
		checks:   []checksapi.Check{failing("alpha"), erroring("alpha")},
		args:     []string{alphaFail},
		wantCode: core.ExitFailure,
		wantOut:  "alpha.fail: a.md:1: bad\nalpha.fail: worse\n",
	},
	{
		name:     "a check selected more than once runs once",
		checks:   []checksapi.Check{passing("beta"), failing("beta")},
		args:     []string{"beta.*", "beta.fail", "beta.fail"},
		wantCode: core.ExitFailure,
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

func TestCmd_Run_passesRootToChecks(t *testing.T) {
	var gotRoot string
	deps, _ := setup(t, checksapi.New("alpha", "root", "", func(_ context.Context, repo *checksapi.Repo) error {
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
