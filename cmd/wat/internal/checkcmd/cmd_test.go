package checkcmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/branch"
	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/cli"
)

const (
	exitOK = 0

	configPath  = ".wat.json"
	defaultBase = "main"

	alphaAll  = "alpha.*"
	alphaFail = "alpha.fail"
	alphaPass = "alpha.pass"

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
	deps := Deps{
		Root:        t.TempDir(),
		ConfigPath:  configPath,
		Checks:      checks,
		DefaultBase: defaultBase,
		BaseChecks:  baseChecks(defaultBase, checks, nil),
		Getenv:      func(string) string { return "" },
		Stdout:      &out,
		SetResult:   func(int) { t.Error("a result, want none") },
	}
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
		args:     []string{"beta.*", "beta.fail", "beta.fail"},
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

func warning(text string) checks.Check {
	check := checks.New("alpha", "branch", "", func(_ context.Context, repo *checks.Repo) error {
		repo.Warn("a.go", 3, fmt.Sprintf("%s since %s", text, repo.Base))
		return nil
	})
	check.Branch = true
	return check
}

func baseChecks(wantBase string, found []checks.Check, err error) func(context.Context, string) ([]checks.Check, error) {
	return func(_ context.Context, base string) ([]checks.Check, error) {
		if base != wantBase {
			return nil, fmt.Errorf("base = %q, want %q", base, wantBase)
		}
		return found, err
	}
}

const (
	otherBase     = "origin/main"
	branchWarning = "alpha.branch: warning: a.go:3: own rules since main\n"
	noBaseHint    = `alpha.branch: could not check: the base does not name a commit; pass --base <ref>, such as origin/main, or set "base" in .wat.json`
	invalidNotice = "wat check: warning: .wat.json: the branch is judged by its own rules, which it may have changed, because main has none that this wat can use: the configuration of the base is not valid: a; b\n"
)

type branchCase struct {
	name     string
	args     []string
	flag     string
	ofBase   []checks.Check
	baseErr  error
	wantBase string
	wantOut  string
	wantErr  string
}

func TestCmd_Run_branchChecks(t *testing.T) {
	invalid := fmt.Errorf("%w: a\nb", ErrInvalidRules)
	tests := []branchCase{
		{name: "the rules of the base judge the branch", ofBase: []checks.Check{failing("beta"), warning("base rules")}, wantBase: defaultBase, wantOut: "alpha.branch: warning: a.go:3: base rules since main\n"},
		{name: "a check the base has off does not run", ofBase: []checks.Check{failing("beta")}, wantBase: defaultBase},
		{name: "--base overrides the setting", flag: otherBase, ofBase: []checks.Check{warning("base rules")}, wantBase: otherBase, wantOut: "alpha.branch: warning: a.go:3: base rules since origin/main\n"},
		{name: "invalid rules of the base", baseErr: invalid, wantBase: defaultBase, wantOut: invalidNotice + branchWarning},
		{name: "invalid rules of the base and no branch check selected", args: []string{alphaPass}, baseErr: invalid, wantBase: defaultBase},
		{name: "no base", baseErr: branch.ErrNoBase, wantBase: defaultBase, wantErr: noBaseHint},
		{name: "no base and no branch check selected", args: []string{alphaPass}, baseErr: branch.ErrNoBase, wantBase: defaultBase},
		{name: "a base that cannot be read", baseErr: errors.New("git is missing"), wantBase: defaultBase, wantErr: "alpha.branch: could not check: git is missing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deps, out := setup(t, passing("alpha"), warning("own rules"))
			deps.BaseChecks = baseChecks(tt.wantBase, tt.ofBase, tt.baseErr)
			cmd := New(deps)
			cmd.Base, cmd.Selectors = tt.flag, tt.args

			err := cmd.Run()

			var got string
			if err != nil {
				got = err.Error()
			}
			if got != tt.wantErr || out.String() != tt.wantOut {
				t.Fatalf("error = %q, stdout = %q, want %q, %q", got, out, tt.wantErr, tt.wantOut)
			}
		})
	}
}

func TestCmd_Run_annotatesWarningsInGitHubActions(t *testing.T) {
	deps, out := setup(t, warning("own rules"))
	deps.Getenv = func(name string) string { return map[string]string{"GITHUB_ACTIONS": "true"}[name] }

	err := New(deps).Run()

	want := fmt.Sprint(branchWarning, "::warning file=a.go,line=3,title=alpha.branch::own rules since main\n")
	if err != nil || out.String() != want {
		t.Fatalf("Run = %v, stdout = %q, want %q", err, out, want)
	}
}

func TestAnnotation(t *testing.T) {
	const check = "m.c"
	tests := []struct {
		name    string
		warning checks.Warning
		want    string
	}{
		{name: "a line", warning: checks.Warning{Check: check, File: "a.go", Line: 3, Message: "odd: a, b"}, want: "::warning file=a.go,line=3,title=m.c::odd: a, b"},
		{name: "no line", warning: checks.Warning{Check: check, File: "a.go", Message: "gone"}, want: "::warning file=a.go,title=m.c::gone"},
		{name: "escaped", warning: checks.Warning{Check: check, File: "a,b:c%.go", Message: "50%\r\nnext"}, want: "::warning file=a%2Cb%3Ac%25.go,title=m.c::50%25%0D%0Anext"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := annotation(tt.warning); got != tt.want {
				t.Fatalf("annotation = %q, want %q", got, tt.want)
			}
		})
	}
}
