package checkcmd

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/cli"
)

const (
	exitOK = 0

	alphaAll  = "alpha.*"
	alphaFail = "alpha.fail"
	betaFail  = "beta.fail"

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
		args:     []string{"beta.*"},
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
		args:     []string{"beta.*", betaFail, betaFail},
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

func TestCmd_Run_commitMessage(t *testing.T) {
	const messageFile = "MSG"
	boom := errors.New("boom")
	tests := []struct {
		name    string
		args    []string
		file    string
		readErr error
		wantOut string
		wantErr string
	}{
		{name: "left out without a message", wantOut: betaFailed},
		{name: "selected without a message", args: []string{"alpha.message"}, wantErr: "alpha.message needs --commit-message"},
		{name: "its module selected without a message", args: []string{alphaAll}, wantErr: "alpha.message needs --commit-message"},
		{name: "another check selected without a message", args: []string{betaFail}, wantOut: betaFailed},
		{name: "selected with a message", args: []string{"alpha.message"}, file: messageFile, wantOut: "alpha.message: feat: x\n"},
		{name: "every check with a message", file: messageFile, wantOut: "alpha.message: feat: x\nbeta.fail: a.md:1: bad\nbeta.fail: worse\n"},
		{name: "an unreadable message runs nothing", file: messageFile, readErr: boom, wantErr: "read the commit message: boom"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			message := checks.New("alpha", "message", "", func(_ context.Context, repo *checks.Repo) error {
				repo.Fail("", repo.CommitMessage)
				return nil
			})
			message.NeedsCommitMessage = true
			deps, out := setup(t, message, failing("beta"))
			deps.SetResult = func(int) {}
			deps.ReadFile = func(path string) ([]byte, error) {
				if path != messageFile {
					t.Errorf("ReadFile(%q), want %q", path, messageFile)
				}
				return []byte("feat: x"), tt.readErr
			}
			cmd := New(deps)
			cmd.Selectors, cmd.CommitMessage = tt.args, tt.file

			err := cmd.Run()

			if out.String() != tt.wantOut {
				t.Errorf("stdout = %q, want %q", out, tt.wantOut)
			}
			if (err != nil) != (tt.wantErr != "") || err != nil && !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %v, want %q", err, tt.wantErr)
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
