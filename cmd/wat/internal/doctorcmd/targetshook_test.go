package doctorcmd

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type targetsHook struct{ targets []common.Target }

func (h targetsHook) Targets() []common.Target { return h.targets }

func (targetsHook) Invoke(context.Context, common.Env, common.Target, common.Event) (common.Output, error) {
	return nil, nil
}
