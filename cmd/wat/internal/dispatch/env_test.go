package dispatch

import (
	"context"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func TestRun_hooksGetTheEnvOfTheRepository(t *testing.T) {
	var gotRoot string
	probe := hook("probe", func(_ context.Context, env common.Env, _ common.Event) (common.Output, error) {
		gotRoot = env.Root()
		return nil, nil
	})
	c := &config.Config{Modules: []config.Enabled{
		{Module: modules.Module{Name: otherName}},
		{Module: modules.Module{Name: "docs", Hooks: []common.Hook{probe}}},
	}}

	if got := run(t, c, `{}`); got != (result{}) {
		t.Fatalf("result = %+v", got)
	}
	if gotRoot != "/repo" {
		t.Fatalf("Root = %q, want /repo", gotRoot)
	}
}
