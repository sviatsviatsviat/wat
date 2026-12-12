package checkcmd

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const (
	exitOK = 0

	alphaAll    = "alpha.*"
	alphaFail   = "alpha.fail"
	checkFail   = "fail"
	checkPass   = "pass"
	moduleAlpha = "alpha"
	moduleGamma = "gamma"

	enableGamma   = `{"gamma": {"enabled": true}}`
	alphaPassOnly = `{"alpha": {"enabled": true, "fail": {"enabled": false}, "error": {"enabled": false}}}`
	enableAlpha   = `{"alpha": {"enabled": true}}`

	betaFailed = "beta.fail: a.md:1: bad\nbeta.fail: worse\n"
)

func fixture() []hooktest.Module {
	passing := hooktest.Check{Name: checkPass, Run: func(context.Context, *checksapi.Repo) error { return nil }}
	failing := hooktest.Check{Name: checkFail, Run: func(_ context.Context, repo *checksapi.Repo) error {
		repo.Fail("a.md:1", "bad")
		repo.Fail("", "worse")
		return nil
	}}
	erroring := hooktest.Check{Name: "error", Run: func(_ context.Context, repo *checksapi.Repo) error {
		repo.Fail("partial", "seen before the error")
		return errors.New("disk on fire")
	}}
	return []hooktest.Module{
		{Name: moduleAlpha, Off: true, Checks: []hooktest.Check{passing, failing, erroring}},
		{Name: "beta", Off: true, Checks: []hooktest.Check{passing, failing}},
		{Name: moduleGamma, Off: true, Checks: []hooktest.Check{passing}},
		{Name: "hooksOnly", Off: true, Hooks: []common.Hook{hooktest.Targeting{{Agent: "claude", Event: "Stop"}}}},
	}
}

func setup(t *testing.T, config string, mods []hooktest.Module) (Deps, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	root := hooktest.Project(t, config)
	var out, errOut bytes.Buffer
	registry := hooktest.Load(t, root, hooktest.Build(hooktest.Agents(), mods...))
	deps := Deps{Root: root, Checks: registry.Checks(), Stdout: &out, Stderr: &errOut}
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
			deps, out, errOut := setup(t, tt.config, fixture())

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
	config   string
	args     []string
	wantCode int
	wantOut  string
	wantErr  []string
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
	},
	{
		name:     "findings exit 1 and print module.check: where: message",
		config:   `{"beta": {"enabled": true}}`,
		wantCode: exitFindings,
		wantOut:  betaFailed,
	},
	{
		name:     "a check error exits 3, keeps its findings and does not stop later checks",
		config:   `{"alpha": {"enabled": true}, "beta": {"enabled": true, "pass": {"enabled": false}}}`,
		wantCode: shared.ExitRuntimeFailure,
		wantOut:  "alpha.fail: a.md:1: bad\nalpha.fail: worse\nalpha.error: partial: seen before the error\nbeta.fail: a.md:1: bad\nbeta.fail: worse\n",
		wantErr:  []string{"alpha.error: could not check: disk on fire"},
	},
	{
		name:     "disabled checks do not run",
		config:   alphaPassOnly,
		wantCode: exitOK,
	},
	{
		name:     "module.* runs only that module's enabled checks",
		config:   `{"alpha": {"enabled": true}, "beta": {"enabled": true}}`,
		args:     []string{"beta.*"},
		wantCode: exitFindings,
		wantOut:  betaFailed,
	},
	{
		name:     "check argument runs one check",
		config:   enableAlpha,
		args:     []string{alphaFail},
		wantCode: exitFindings,
		wantOut:  "alpha.fail: a.md:1: bad\nalpha.fail: worse\n",
	},
	{
		name:     "a check selected more than once runs once",
		config:   `{"beta": {"enabled": true}}`,
		args:     []string{"beta.*", "beta.fail", "beta.fail"},
		wantCode: exitFindings,
		wantOut:  betaFailed,
	},
	{
		name:     "unknown module",
		config:   "",
		args:     []string{"nope.*"},
		wantCode: shared.ExitUsage,
		wantErr:  []string{`no enabled check matches "nope.*"`},
	},
	{
		name:     "module name alone",
		config:   enableAlpha,
		args:     []string{moduleAlpha},
		wantCode: shared.ExitUsage,
		wantErr:  []string{`no enabled check matches "alpha"`},
	},
	{
		name:     "disabled module matches nothing",
		config:   "",
		args:     []string{alphaAll},
		wantCode: shared.ExitUsage,
		wantErr:  []string{`no enabled check matches "alpha.*"`},
	},
	{
		name:     "enabled module without checks",
		config:   `{"hooksOnly": {"enabled": true}}`,
		args:     []string{"hooksOnly.*"},
		wantCode: shared.ExitUsage,
		wantErr:  []string{`no enabled check matches "hooksOnly.*"`},
	},
	{
		name:     "enabled module whose checks are all off matches nothing",
		config:   `{"alpha": {"enabled": true, "pass": {"enabled": false}, "fail": {"enabled": false}, "error": {"enabled": false}}}`,
		args:     []string{alphaAll},
		wantCode: shared.ExitUsage,
		wantErr:  []string{`no enabled check matches "alpha.*"`},
	},
	{
		name:     "unknown check",
		config:   enableAlpha,
		args:     []string{"alpha.nope"},
		wantCode: shared.ExitUsage,
		wantErr:  []string{`no enabled check matches "alpha.nope"`},
	},
	{
		name:     "disabled check",
		config:   alphaPassOnly,
		args:     []string{alphaFail},
		wantCode: shared.ExitUsage,
		wantErr:  []string{`no enabled check matches "alpha.fail"`},
	},
	{
		name:     "a bad argument runs nothing",
		config:   enableAlpha,
		args:     []string{alphaFail, "nope.*"},
		wantCode: shared.ExitUsage,
		wantErr:  []string{`no enabled check matches "nope.*"`},
	},
	{
		name:     "a wildcard stands only for a whole check name",
		config:   enableAlpha,
		args:     []string{"alpha.f*"},
		wantCode: shared.ExitUsage,
		wantErr:  []string{`no enabled check matches "alpha.f*"`},
	},
	{
		name:     "a bare wildcard",
		config:   enableAlpha,
		args:     []string{"*"},
		wantCode: shared.ExitUsage,
		wantErr:  []string{`no enabled check matches "*"`},
	},
}

func TestCmd_Run_passesRootToChecks(t *testing.T) {
	var gotRoot string
	mods := []hooktest.Module{{Name: moduleAlpha, Off: true, Checks: []hooktest.Check{{Name: "root", Run: func(_ context.Context, repo *checksapi.Repo) error {
		gotRoot = repo.Root
		return nil
	}}}}}
	deps, _, errOut := setup(t, enableAlpha, mods)
	root := deps.Root

	if code := exitCode(t, New(deps).Run()); code != exitOK {
		t.Fatalf("exit = %d, stderr %q", code, errOut)
	}
	if gotRoot != root {
		t.Fatalf("Repo.Root = %q, want %q", gotRoot, root)
	}
}

func TestCmd_Run_projectError(t *testing.T) {
	var out, errOut bytes.Buffer
	deps := Deps{ProjectErr: errors.New("permission denied"), Stdout: &out, Stderr: &errOut}

	code := exitCode(t, New(deps).Run())
	if code != shared.ExitRuntimeFailure {
		t.Fatalf("exit = %d, want %d", code, shared.ExitRuntimeFailure)
	}
	if out.Len() != 0 || !strings.Contains(errOut.String(), "permission denied") {
		t.Fatalf("stdout %q, stderr %q", out.String(), errOut.String())
	}
}
