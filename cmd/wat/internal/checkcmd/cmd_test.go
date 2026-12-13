package checkcmd

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/checksapi"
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

func setup(t *testing.T, checks ...checksapi.Check) (Deps, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	var out, errOut bytes.Buffer
	deps := Deps{Root: t.TempDir(), Checks: checks, Stdout: &out, Stderr: &errOut}
	return deps, &out, &errOut
}

func exitCode(t *testing.T, err error) int {
	t.Helper()
	if err == nil {
		return exitOK
	}
	var code shared.Status
	if !errors.As(err, &code) {
		t.Fatalf("Run() = %v, want a shared.Status", err)
	}
	return int(code)
}

func TestCmd_Run(t *testing.T) {
	for _, tt := range runCases {
		t.Run(tt.name, func(t *testing.T) {
			deps, out, errOut := setup(t, tt.checks...)

			cmd := New(deps)
			cmd.Selectors = tt.args

			code := exitCode(t, cmd.Run())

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
		wantCode: exitFindings,
		wantOut:  betaFailed,
	},
	{
		name:     "a check error exits 3, keeps its findings and does not stop later checks",
		checks:   []checksapi.Check{failing("alpha"), erroring("alpha"), failing("beta")},
		wantCode: shared.ExitRuntimeFailure,
		wantOut:  "alpha.fail: a.md:1: bad\nalpha.fail: worse\nalpha.error: partial: seen before the error\nbeta.fail: a.md:1: bad\nbeta.fail: worse\n",
		wantErr:  []string{"alpha.error: could not check: disk on fire"},
	},
	{
		name:     "module.* runs only that module's checks",
		checks:   []checksapi.Check{failing("alpha"), passing("beta"), failing("beta")},
		args:     []string{"beta.*"},
		wantCode: exitFindings,
		wantOut:  betaFailed,
	},
	{
		name:     "check argument runs one check",
		checks:   []checksapi.Check{failing("alpha"), erroring("alpha")},
		args:     []string{alphaFail},
		wantCode: exitFindings,
		wantOut:  "alpha.fail: a.md:1: bad\nalpha.fail: worse\n",
	},
	{
		name:     "a check selected more than once runs once",
		checks:   []checksapi.Check{passing("beta"), failing("beta")},
		args:     []string{"beta.*", "beta.fail", "beta.fail"},
		wantCode: exitFindings,
		wantOut:  betaFailed,
	},
	{
		name:     "unknown module",
		checks:   alpha,
		args:     []string{"nope.*"},
		wantCode: shared.ExitUsage,
		wantErr:  []string{`no enabled check matches "nope.*"`},
	},
	{
		name:     "module name alone",
		checks:   alpha,
		args:     []string{"alpha"},
		wantCode: shared.ExitUsage,
		wantErr:  []string{`no enabled check matches "alpha"`},
	},
	{
		name:     "a module without enabled checks matches nothing",
		args:     []string{alphaAll},
		wantCode: shared.ExitUsage,
		wantErr:  []string{`no enabled check matches "alpha.*"`},
	},
	{
		name:     "unknown check",
		checks:   alpha,
		args:     []string{"alpha.nope"},
		wantCode: shared.ExitUsage,
		wantErr:  []string{`no enabled check matches "alpha.nope"`},
	},
	{
		name:     "a bad argument runs nothing",
		checks:   alpha,
		args:     []string{alphaFail, "nope.*"},
		wantCode: shared.ExitUsage,
		wantErr:  []string{`no enabled check matches "nope.*"`},
	},
	{
		name:     "a wildcard stands only for a whole check name",
		checks:   alpha,
		args:     []string{"alpha.f*"},
		wantCode: shared.ExitUsage,
		wantErr:  []string{`no enabled check matches "alpha.f*"`},
	},
	{
		name:     "a bare wildcard",
		checks:   alpha,
		args:     []string{"*"},
		wantCode: shared.ExitUsage,
		wantErr:  []string{`no enabled check matches "*"`},
	},
}

func TestCmd_Run_passesRootToChecks(t *testing.T) {
	var gotRoot string
	deps, _, errOut := setup(t, checksapi.New("alpha", "root", "", func(_ context.Context, repo *checksapi.Repo) error {
		gotRoot = repo.Root
		return nil
	}))

	if code := exitCode(t, New(deps).Run()); code != exitOK {
		t.Fatalf("exit = %d, stderr %q", code, errOut)
	}
	if gotRoot != deps.Root {
		t.Fatalf("Repo.Root = %q, want %q", gotRoot, deps.Root)
	}
}
