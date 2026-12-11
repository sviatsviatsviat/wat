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

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/configtest"
)

const (
	alphaFail   = "alpha/fail"
	alphaPass   = "alpha/pass"
	checkFail   = "fail"
	checkPass   = "pass"
	moduleAlpha = "alpha"
	moduleGamma = "gamma"

	// enableGamma enables gamma, whose one check is pass.
	enableGamma = `{"gamma": {"enabled": true}}`
	// alphaPassOnly enables the module alpha with only its check pass.
	alphaPassOnly = `{"alpha": {"enabled": true, "fail": {"enabled": false}, "error": {"enabled": false}}}`
	// enableAlpha enables the module alpha with all its checks.
	enableAlpha = `{"alpha": {"enabled": true}}`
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
		{Name: moduleAlpha, Off: true, Checks: func(src setting.Source) []checksapi.Check {
			return []checksapi.Check{o.check(src, checkPass, nil), o.check(src, checkFail, failing), o.check(src, "error", erroring)}
		}},
		{Name: "beta", Off: true, Checks: func(src setting.Source) []checksapi.Check {
			return []checksapi.Check{o.check(src, checkPass, nil), o.check(src, checkFail, failing)}
		}},
		{Name: moduleGamma, Off: true, Checks: func(src setting.Source) []checksapi.Check { return []checksapi.Check{o.check(src, checkPass, nil)} }},
		{Name: "hooks-only", Off: true, Hooks: []common.Hook{hooktest.Targeting{{Agent: "claude", Event: "Stop"}}}},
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
	wantErr  []string // substrings of stderr; nil means stderr is empty
	wantRan  []string
}

var runCases = []runCase{
	{
		name:     "no modules enabled",
		config:   "",
		wantCode: ExitOK,
	},
	{
		name:     "passing checks only",
		config:   enableGamma,
		wantCode: ExitOK,
		wantRan:  []string{checkPass},
	},
	{
		name:     "findings exit 1 and print module/check: where: message",
		config:   `{"beta": {"enabled": true}}`,
		wantCode: ExitFindings,
		wantOut:  "beta/fail: a.md:1: bad\nbeta/fail: worse\n",
		wantRan:  []string{checkPass, checkFail},
	},
	{
		name:     "a check error exits 3, keeps its findings and does not stop later checks",
		config:   `{"alpha": {"enabled": true}, "beta": {"enabled": true, "pass": {"enabled": false}}}`,
		wantCode: ExitError,
		wantOut:  "alpha/fail: a.md:1: bad\nalpha/fail: worse\nalpha/error: partial: seen before the error\nbeta/fail: a.md:1: bad\nbeta/fail: worse\n",
		wantErr:  []string{"alpha/error: could not check: disk on fire"},
		wantRan:  []string{checkPass, checkFail, "error", checkFail},
	},
	{
		name:     "disabled checks do not run",
		config:   alphaPassOnly,
		wantCode: ExitOK,
		wantRan:  []string{checkPass},
	},
	{
		name:     "module argument runs that module's enabled checks",
		config:   `{"alpha": {"enabled": true, "fail": {"enabled": false}, "error": {"enabled": false}}, "gamma": {"enabled": true}}`,
		args:     []string{moduleGamma},
		wantCode: ExitOK,
		wantRan:  []string{checkPass},
	},
	{
		name:     "check argument runs one check",
		config:   enableAlpha,
		args:     []string{alphaFail},
		wantCode: ExitFindings,
		wantOut:  "alpha/fail: a.md:1: bad\nalpha/fail: worse\n",
		wantRan:  []string{checkFail},
	},
	{
		name:     "argument order does not change run order and duplicates run once",
		config:   `{"alpha": {"enabled": true}, "gamma": {"enabled": true}}`,
		args:     []string{moduleGamma, alphaFail, alphaPass, alphaPass, "gamma/pass"},
		wantCode: ExitFindings,
		wantOut:  "alpha/fail: a.md:1: bad\nalpha/fail: worse\n",
		wantRan:  []string{checkPass, checkFail, checkPass},
	},
	{
		name:     "unknown module",
		config:   "",
		args:     []string{"nope"},
		wantCode: ExitUsage,
		wantErr:  []string{`module "nope" has no enabled checks`},
	},
	{
		name:     "disabled module runs nothing",
		config:   "",
		args:     []string{moduleAlpha},
		wantCode: ExitOK,
	},
	{
		name:     "enabled module without checks",
		config:   `{"hooks-only": {"enabled": true}}`,
		args:     []string{"hooks-only"},
		wantCode: ExitUsage,
		wantErr:  []string{`module "hooks-only" has no enabled checks`},
	},
	{
		name:     "enabled module whose checks are all off runs nothing",
		config:   `{"alpha": {"enabled": true, "pass": {"enabled": false}, "fail": {"enabled": false}, "error": {"enabled": false}}}`,
		args:     []string{moduleAlpha},
		wantCode: ExitOK,
	},
	{
		name:     "unknown check",
		config:   enableAlpha,
		args:     []string{"alpha/nope"},
		wantCode: ExitUsage,
		wantErr:  []string{`module "alpha" has no check "nope"`},
	},
	{
		name:     "disabled check",
		config:   alphaPassOnly,
		args:     []string{alphaFail},
		wantCode: ExitUsage,
		wantErr:  []string{"check alpha/fail is not enabled in .wat.json"},
	},
	{
		name:     "a bad argument runs nothing",
		config:   enableAlpha,
		args:     []string{alphaPass, "nope"},
		wantCode: ExitUsage,
		wantErr:  []string{`module "nope" has no enabled checks`},
	},
	{
		name:     "malformed argument",
		config:   enableAlpha,
		args:     []string{"alpha/"},
		wantCode: ExitUsage,
		wantErr:  []string{`invalid argument "alpha/"`},
	},
	{
		name:     "too many path parts",
		config:   enableAlpha,
		args:     []string{"alpha/fail/x"},
		wantCode: ExitUsage,
		wantErr:  []string{`invalid argument "alpha/fail/x"`},
	},
	{
		name:     "configuration naming an unknown module",
		config:   `{"nope": {}}`,
		wantCode: ExitError,
		wantErr:  []string{"wat check:", `no module named "nope"`},
	},
	{
		name:     "configuration naming an unknown check",
		config:   `{"alpha": {"nope": {"enabled": true}}}`,
		wantCode: ExitError,
		wantErr:  []string{`module "alpha" has no check "nope"`},
	},
}

func TestRun_passesRootToChecks(t *testing.T) {
	var gotRoot string
	mods := []hooktest.Module{{Name: moduleAlpha, Off: true, Checks: func(src setting.Source) []checksapi.Check {
		return []checksapi.Check{checksapi.Plain(src, "root", "", func(_ context.Context, repo *checksapi.Repo) error {
			gotRoot = repo.Root
			return nil
		})}
	}}}
	deps, _, errOut := setup(t, enableAlpha, mods)
	root := deps.Root

	if code := Run(context.Background(), nil, deps); code != ExitOK {
		t.Fatalf("exit = %d, stderr %q", code, errOut)
	}
	if gotRoot != root {
		t.Fatalf("Repo.Root = %q, want %q", gotRoot, root)
	}
}

func TestRun_passesSettingsToChecks(t *testing.T) {
	var got []limit
	mods := []hooktest.Module{{Name: moduleAlpha, Checks: func(src setting.Source) []checksapi.Check {
		return []checksapi.Check{checksapi.New(src, "opt", "", defaultLimit(), func(_ context.Context, _ *checksapi.Repo, l limit) error {
			got = append(got, l)
			return nil
		})}
	}}}
	tests := []struct {
		name   string
		config string
		want   limit
	}{
		{name: "configured", config: `{"alpha": {"opt": {"kib": 9}}}`, want: limit{KiB: 9}},
		{name: "defaults", config: "", want: limit{KiB: 5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got = nil
			deps, _, errOut := setup(t, tt.config, mods)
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
	var out, errOut bytes.Buffer
	deps := Deps{ProjectErr: errors.New("missing .wat.json"), Stdout: &out, Stderr: &errOut}

	code := Run(context.Background(), nil, deps)
	if code != ExitError {
		t.Fatalf("exit = %d, want %d", code, ExitError)
	}
	if out.Len() != 0 || !strings.Contains(errOut.String(), ".wat.json") {
		t.Fatalf("stdout %q, stderr %q", out.String(), errOut.String())
	}
}
