package hookcmd

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type runnerFunc func(context.Context, common.HookCall) int

func (f runnerFunc) Run(ctx context.Context, call common.HookCall) int { return f(ctx, call) }
