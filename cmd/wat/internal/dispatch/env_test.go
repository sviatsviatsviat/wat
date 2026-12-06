package dispatch

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
)

func TestRun_hooksGetTheEnvOfTheirModule(t *testing.T) {
	failing := module.Check{Name: "broken", Run: func(context.Context, *module.Repo) error { return errors.New("no access") }}
	finding := module.Check{Name: "style", Run: func(_ context.Context, r *module.Repo) error {
		r.Fail("a.md:1", "bad")
		return nil
	}}
	other := module.Check{Name: "other", Run: func(_ context.Context, r *module.Repo) error {
		r.Fail("", "from the other module")
		return nil
	}}

	var gotRoot string
	var gotFindings []module.Finding
	var gotErr error
	probe := hook("probe", func(ctx context.Context, env module.Env, _ hookkit.Event) (hookkit.Output, error) {
		gotRoot = env.Root()
		gotFindings, gotErr = env.Checks(ctx)
		return nil, nil
	})
	c := &config.Config{Modules: []config.Enabled{
		{Module: module.Module{Name: "other"}, Checks: []module.Check{other}},
		{Module: module.Module{Name: "docs", Hooks: []module.Hook{probe}}, Checks: []module.Check{finding, failing}},
	}}

	if got := run(t, c, "fake", "TestEvent", `{}`); got != (result{}) {
		t.Fatalf("result = %+v", got)
	}
	if gotRoot != "/repo" {
		t.Fatalf("Root = %q, want /repo", gotRoot)
	}
	want := []module.Finding{{Module: "docs", Check: "style", Where: "a.md:1", Message: "bad"}}
	if !reflect.DeepEqual(gotFindings, want) {
		t.Fatalf("Checks findings = %v, want %v (only the module's own checks)", gotFindings, want)
	}
	if gotErr == nil || !strings.Contains(gotErr.Error(), "docs/broken: could not check: no access") {
		t.Fatalf("Checks error = %v, want the failed check named", gotErr)
	}
}

func TestModuleEnv_Checks(t *testing.T) {
	ran := 0
	ok := module.Check{Name: "ok", Run: func(context.Context, *module.Repo) error { ran++; return nil }}
	bad := module.Check{Name: "bad", Run: func(_ context.Context, r *module.Repo) error {
		ran++
		r.Fail("", "partial finding")
		return errors.New("boom")
	}}
	env := moduleEnv{root: "/r", module: "m", checks: []module.Check{bad, ok}}
	findings, err := env.Checks(context.Background())
	if ran != 2 {
		t.Fatalf("checks run = %d, want both despite the failure", ran)
	}
	if len(findings) != 1 || findings[0].Message != "partial finding" {
		t.Fatalf("findings = %v, want the one reported before the failure", findings)
	}
	if err == nil || !strings.Contains(err.Error(), "m/bad: could not check: boom") {
		t.Fatalf("error = %v", err)
	}

	none, err := moduleEnv{root: "/r", module: "m"}.Checks(context.Background())
	if none != nil || err != nil {
		t.Fatalf("no checks: findings = %v, err = %v, want nil and nil", none, err)
	}
}
