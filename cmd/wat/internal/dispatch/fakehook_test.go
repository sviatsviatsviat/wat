package dispatch

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// fakeHook is a common.Hook that targets the given events and calls run.
type fakeHook struct {
	name    string
	targets []common.Target
	run     func(ctx context.Context, env common.Env, ev common.Event) (common.Output, error)
}

func (h fakeHook) Targets() []common.Target { return h.targets }

func (h fakeHook) Invoke(ctx context.Context, env common.Env, _ common.Target, ev common.Event) (common.Output, error) {
	return h.run(ctx, env, ev)
}
