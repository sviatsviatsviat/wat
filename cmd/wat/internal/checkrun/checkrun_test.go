package checkrun

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/setting"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
)

const (
	gammaTOML = "gamma.toml"
)

const (
	alphaFail       = "alpha/fail"
	alphaPass       = "alpha/pass"
	alphaTOML       = "alpha.toml"
	checkFail       = "fail"
	checkPass       = "pass"
	enablePassCheck = "[checks.pass]\nenabled = true\n"
	moduleAlpha     = "alpha"
	moduleGamma     = "gamma"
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
		{Name: moduleAlpha, Checks: func(src setting.Source) []checksapi.Check {
			return []checksapi.Check{o.check(src, checkPass, nil), o.check(src, checkFail, failing), o.check(src, "error", erroring)}
		}},
		{Name: "beta", Checks: func(src setting.Source) []checksapi.Check {
			return []checksapi.Check{o.check(src, checkPass, nil), o.check(src, checkFail, failing)}
		}},
		{Name: moduleGamma, Checks: func(src setting.Source) []checksapi.Check { return []checksapi.Check{o.check(src, checkPass, nil)} }},
		{Name: "hooks-only", Hooks: []common.Hook{hooktest.Targeting{{Agent: "claude", Event: "Stop"}}}},
	}
}

const allChecks = "[checks.pass]\nenabled = true\n[checks.fail]\nenabled = true\n[checks.error]\nenabled = true\n"

func setup(t *testing.T, files map[string]string, mods []hooktest.Module) (Deps, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	root := hooktest.Project(t, files)
	var out, errOut bytes.Buffer
	deps := Deps{
		Project: project.DefaultDeps(),
		Config:  config.DefaultDeps(),
		Modules: hooktest.Build(hooktest.Agents(), mods...),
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
	for _, tt := range runCases {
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

type runCase struct {
	name     string
	files    map[string]string
	args     []string
	wantCode int
	wantOut  string
	wantErr  []string // substrings of stderr; nil means stderr is empty
	wantRan  []string
}

var runCases = []runCase{
	{
		name:     "no modules enabled",
		files:    map[string]string{},
		wantCode: ExitOK,
	},
	{
		name:     "passing checks only",
		files:    map[string]string{gammaTOML: enablePassCheck},
		wantCode: ExitOK,
		wantRan:  []string{checkPass},
	},
	{
		name:     "findings exit 1 and print module/check: where: message",
		files:    map[string]string{"beta.toml": "[checks.pass]\nenabled = true\n[checks.fail]\nenabled = true\n"},
		wantCode: ExitFindings,
		wantOut:  "beta/fail: a.md:1: bad\nbeta/fail: worse\n",
		wantRan:  []string{checkPass, checkFail},
	},
	{
		name:     "a check error exits 3, keeps its findings and does not stop later checks",
		files:    map[string]string{alphaTOML: allChecks, "beta.toml": "[checks.fail]\nenabled = true\n"},
		wantCode: ExitError,
		wantOut:  "alpha/fail: a.md:1: bad\nalpha/fail: worse\nalpha/error: partial: seen before the error\nbeta/fail: a.md:1: bad\nbeta/fail: worse\n",
		wantErr:  []string{"alpha/error: could not check: disk on fire"},
		wantRan:  []string{checkPass, checkFail, "error", checkFail},
	},
	{
		name:     "disabled checks do not run",
		files:    map[string]string{alphaTOML: "[checks.pass]\nenabled = true\n[checks.fail]\nenabled = false\n"},
		wantCode: ExitOK,
		wantRan:  []string{checkPass},
	},
	{
		name:     "module argument runs that module's enabled checks",
		files:    map[string]string{alphaTOML: enablePassCheck, gammaTOML: enablePassCheck},
		args:     []string{moduleGamma},
		wantCode: ExitOK,
		wantRan:  []string{checkPass},
	},
	{
		name:     "check argument runs one check",
		files:    map[string]string{alphaTOML: allChecks},
		args:     []string{alphaFail},
		wantCode: ExitFindings,
		wantOut:  "alpha/fail: a.md:1: bad\nalpha/fail: worse\n",
		wantRan:  []string{checkFail},
	},
	{
		name:     "argument order does not change run order and duplicates run once",
		files:    map[string]string{alphaTOML: allChecks, gammaTOML: enablePassCheck},
		args:     []string{moduleGamma, alphaFail, alphaPass, alphaPass, "gamma/pass"},
		wantCode: ExitFindings,
		wantOut:  "alpha/fail: a.md:1: bad\nalpha/fail: worse\n",
		wantRan:  []string{checkPass, checkFail, checkPass},
	},
	{
		name:     "unknown module",
		files:    map[string]string{},
		args:     []string{"nope"},
		wantCode: ExitUsage,
		wantErr:  []string{`module "nope" has no enabled checks`},
	},
	{
		name:     "module without a config file",
		files:    map[string]string{},
		args:     []string{moduleAlpha},
		wantCode: ExitUsage,
		wantErr:  []string{`module "alpha" has no enabled checks`},
	},
	{
		name:     "enabled module without checks",
		files:    map[string]string{"hooks-only.toml": ""},
		args:     []string{"hooks-only"},
		wantCode: ExitUsage,
		wantErr:  []string{`module "hooks-only" has no enabled checks`},
	},
	{
		name:     "enabled module whose checks are all off runs nothing",
		files:    map[string]string{alphaTOML: ""},
		args:     []string{moduleAlpha},
		wantCode: ExitOK,
	},
	{
		name:     "unknown check",
		files:    map[string]string{alphaTOML: allChecks},
		args:     []string{"alpha/nope"},
		wantCode: ExitUsage,
		wantErr:  []string{`module "alpha" has no check "nope"`},
	},
	{
		name:     "disabled check",
		files:    map[string]string{alphaTOML: enablePassCheck},
		args:     []string{alphaFail},
		wantCode: ExitUsage,
		wantErr:  []string{"check alpha/fail is not enabled"},
	},
	{
		name:     "a bad argument runs nothing",
		files:    map[string]string{alphaTOML: allChecks},
		args:     []string{alphaPass, "nope"},
		wantCode: ExitUsage,
		wantErr:  []string{`module "nope" has no enabled checks`},
	},
	{
		name:     "malformed argument",
		files:    map[string]string{alphaTOML: allChecks},
		args:     []string{"alpha/"},
		wantCode: ExitUsage,
		wantErr:  []string{`invalid argument "alpha/"`},
	},
	{
		name:     "too many path parts",
		files:    map[string]string{alphaTOML: allChecks},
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
		files:    map[string]string{alphaTOML: "[checks.nope]\nenabled = true\n"},
		wantCode: ExitError,
		wantErr:  []string{`module "alpha" has no check "nope"`},
	},
}

func TestRun_passesRootToChecks(t *testing.T) {
	var gotRoot string
	mods := []hooktest.Module{{Name: moduleAlpha, Checks: func(src setting.Source) []checksapi.Check {
		return []checksapi.Check{checksapi.Plain(src, "root", "", func(_ context.Context, repo *checksapi.Repo) error {
			gotRoot = repo.Root
			return nil
		})}
	}}}
	deps, _, errOut := setup(t, map[string]string{alphaTOML: "[checks.root]\nenabled = true\n"}, mods)
	root := deps.Project.Getenv(project.ProjectDirEnv)

	if code := Run(context.Background(), nil, deps); code != ExitOK {
		t.Fatalf("exit = %d, stderr %q", code, errOut)
	}
	if gotRoot != root {
		t.Fatalf("Repo.Root = %q, want %q", gotRoot, root)
	}
}

func TestRun_passesSettingsToChecks(t *testing.T) {
	var got []limit
	build := hooktest.Build(hooktest.Agents(), hooktest.Module{Name: moduleAlpha, Checks: func(src setting.Source) []checksapi.Check {
		return []checksapi.Check{checksapi.New(src, "opt", "", func(_ context.Context, _ *checksapi.Repo, l *limit) error {
			got = append(got, *l)
			return nil
		})}
	}})
	tests := []struct {
		name string
		toml string
		want limit
	}{
		{name: "configured", toml: "[checks.opt]\nenabled = true\nkib = 9\n", want: limit{KiB: 9}},
		{name: "defaults", toml: "[checks.opt]\nenabled = true\n", want: limit{KiB: 5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got = nil
			deps, _, errOut := setup(t, map[string]string{alphaTOML: tt.toml}, nil)
			deps.Modules = build
			if code := Run(context.Background(), nil, deps); code != ExitOK {
				t.Fatalf("exit = %d, stderr %q", code, errOut)
			}
			if len(got) != 1 || got[0] != tt.want {
				t.Fatalf("settings = %#v, want [%#v]", got, tt.want)
			}
		})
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
