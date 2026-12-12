package modules

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type stubHook struct {
	targets []common.Target
}

func (h stubHook) Targets() []common.Target { return h.targets }

func (stubHook) Invoke(context.Context, common.Env, common.Target, common.Event) (common.Output, error) {
	return nil, nil
}
