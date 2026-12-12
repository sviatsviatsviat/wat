package checkrun

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/configtest"
)

const (
	alphaAll    = "alpha.*"
	alphaFail   = "alpha.fail"
	alphaPass   = "alpha.pass"
	checkFail   = "fail"
	checkPass   = "pass"
	moduleAlpha = "alpha"
	gammaAll    = "gamma.*"
	moduleGamma = "gamma"

	enableGamma   = `{"gamma": {"enabled": true}}`
	alphaPassOnly = `{"alpha": {"enabled": true, "fail": {"enabled": false}, "error": {"enabled": false}}}`
	enableAlpha   = `{"alpha": {"enabled": true}}`
)

func fixture(o *order) []hooktest.Module {
	failing := func(repo *checksapi.Repo) error {
		repo.Fail("a.md:1", "bad")
		repo.Fail("", "worse")
		return nil
	}
	erroring := func(repo *checksapi.Repo) error {
		repo.Fail("partial", "seen before the error")
		return errors.New("disk on fire")
	}
	return []hooktest.Module{
		{Name: moduleAlpha, Off: true, Checks: []hooktest.Check{o.check(checkPass, nil), o.check(checkFail, failing), o.check("error", erroring)}},
		{Name: "beta", Off: true, Checks: []hooktest.Check{o.check(checkPass, nil), o.check(checkFail, failing)}},
		{Name: moduleGamma, Off: true, Checks: []hooktest.Check{o.check(checkPass, nil)}},
		{Name: "hooksOnly", Off: true, Hooks: []common.Hook{hooktest.Targeting{{Agent: "claude", Event: "Stop"}}}},
	}
}

func setup(t *testing.T, config string, mods []hooktest.Module) (Deps, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	root := hooktest.Project(t, config)
	var out, errOut bytes.Buffer
	registry, err := configtest.Load(root, hooktest.Build(hooktest.Agents(), mods...))
	deps := Deps{Root: root, ProjectErr: err, Stdout: &out, Stderr: &errOut}
	if err == nil {
		deps.Checks = registry.Checks()
	}
	return deps, &out, &errOut
}

func TestRun(t *testing.T) {
	for _, tt := range runCases {
		t.Run(tt.name, func(t *testing.T) {
			o := &order{}
			deps, out, errOut := setup(t, tt.config, fixture(o))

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

type runCase struct {
	name     string
	config   string
	args     []string
	wantCode int
	wantOut  string
	wantErr  []string
	wantRan  []string
}

var runCases = []runCase{
	{
		name:     "no modules enabled",
		config:   "",
		wantCode: exitOK,
	},
	{
		name:     "passing checks only",
		config:   enableGamma,
		wantCode: exitOK,
		wantRan:  []string{checkPass},
	},
	{
		name:     "findings exit 1 and print module.check: where: message",
		config:   `{"beta": {"enabled": true}}`,
		wantCode: exitFindings,
		wantOut:  "beta.fail: a.md:1: bad\nbeta.fail: worse\n",
		wantRan:  []string{checkPass, checkFail},
	},
	{
		name:     "a check error exits 3, keeps its findings and does not stop later checks",
		config:   `{"alpha": {"enabled": true}, "beta": {"enabled": true, "pass": {"enabled": false}}}`,
		wantCode: exitError,
		wantOut:  "alpha.fail: a.md:1: bad\nalpha.fail: worse\nalpha.error: partial: seen before the error\nbeta.fail: a.md:1: bad\nbeta.fail: worse\n",
		wantErr:  []string{"alpha.error: could not check: disk on fire"},
		wantRan:  []string{checkPass, checkFail, "error", checkFail},
	},
	{
		name:     "disabled checks do not run",
		config:   alphaPassOnly,
		wantCode: exitOK,
		wantRan:  []string{checkPass},
	},
	{
		name:     "module.* runs that module's enabled checks",
		config:   `{"alpha": {"enabled": true, "fail": {"enabled": false}, "error": {"enabled": false}}, "gamma": {"enabled": true}}`,
		args:     []string{gammaAll},
		wantCode: exitOK,
		wantRan:  []string{checkPass},
	},
	{
		name:     "check argument runs one check",
		config:   enableAlpha,
		args:     []string{alphaFail},
		wantCode: exitFindings,
		wantOut:  "alpha.fail: a.md:1: bad\nalpha.fail: worse\n",
		wantRan:  []string{checkFail},
	},
	{
		name:     "argument order does not change run order and duplicates run once",
		config:   `{"alpha": {"enabled": true}, "gamma": {"enabled": true}}`,
		args:     []string{gammaAll, alphaFail, alphaPass, alphaPass, "gamma.pass"},
		wantCode: exitFindings,
		wantOut:  "alpha.fail: a.md:1: bad\nalpha.fail: worse\n",
		wantRan:  []string{checkPass, checkFail, checkPass},
	},
	{
		name:     "unknown module",
		config:   "",
		args:     []string{"nope.*"},
		wantCode: exitUsage,
		wantErr:  []string{`no enabled check matches "nope.*"`},
	},
	{
		name:     "module name alone",
		config:   enableAlpha,
		args:     []string{moduleAlpha},
		wantCode: exitUsage,
		wantErr:  []string{`no enabled check matches "alpha"`},
	},
	{
		name:     "disabled module matches nothing",
		config:   "",
		args:     []string{alphaAll},
		wantCode: exitUsage,
		wantErr:  []string{`no enabled check matches "alpha.*"`},
	},
	{
		name:     "enabled module without checks",
		config:   `{"hooksOnly": {"enabled": true}}`,
		args:     []string{"hooksOnly.*"},
		wantCode: exitUsage,
		wantErr:  []string{`no enabled check matches "hooksOnly.*"`},
	},
	{
		name:     "enabled module whose checks are all off matches nothing",
		config:   `{"alpha": {"enabled": true, "pass": {"enabled": false}, "fail": {"enabled": false}, "error": {"enabled": false}}}`,
		args:     []string{alphaAll},
		wantCode: exitUsage,
		wantErr:  []string{`no enabled check matches "alpha.*"`},
	},
	{
		name:     "unknown check",
		config:   enableAlpha,
		args:     []string{"alpha.nope"},
		wantCode: exitUsage,
		wantErr:  []string{`no enabled check matches "alpha.nope"`},
	},
	{
		name:     "disabled check",
		config:   alphaPassOnly,
		args:     []string{alphaFail},
		wantCode: exitUsage,
		wantErr:  []string{`no enabled check matches "alpha.fail"`},
	},
	{
		name:     "a bad argument runs nothing",
		config:   enableAlpha,
		args:     []string{alphaPass, "nope.*"},
		wantCode: exitUsage,
		wantErr:  []string{`no enabled check matches "nope.*"`},
	},
	{
		name:     "a wildcard stands only for a whole check name",
		config:   enableAlpha,
		args:     []string{"alpha.f*"},
		wantCode: exitUsage,
		wantErr:  []string{`no enabled check matches "alpha.f*"`},
	},
	{
		name:     "a bare wildcard",
		config:   enableAlpha,
		args:     []string{"*"},
		wantCode: exitUsage,
		wantErr:  []string{`no enabled check matches "*"`},
	},
	{
		name:     "configuration naming an unknown module",
		config:   `{"nope": {}}`,
		wantCode: exitError,
		wantErr:  []string{"wat check:", `no module named "nope"`},
	},
}

func TestRun_passesRootToChecks(t *testing.T) {
	var gotRoot string
	mods := []hooktest.Module{{Name: moduleAlpha, Off: true, Checks: []hooktest.Check{{Name: "root", Run: func(_ context.Context, repo *checksapi.Repo) error {
		gotRoot = repo.Root
		return nil
	}}}}}
	deps, _, errOut := setup(t, enableAlpha, mods)
	root := deps.Root

	if code := Run(context.Background(), nil, deps); code != exitOK {
		t.Fatalf("exit = %d, stderr %q", code, errOut)
	}
	if gotRoot != root {
		t.Fatalf("Repo.Root = %q, want %q", gotRoot, root)
	}
}

func TestRun_projectError(t *testing.T) {
	var out, errOut bytes.Buffer
	deps := Deps{ProjectErr: errors.New("permission denied"), Stdout: &out, Stderr: &errOut}

	code := Run(context.Background(), nil, deps)
	if code != exitError {
		t.Fatalf("exit = %d, want %d", code, exitError)
	}
	if out.Len() != 0 || !strings.Contains(errOut.String(), "permission denied") {
		t.Fatalf("stdout %q, stderr %q", out.String(), errOut.String())
	}
}
