package modules

import (
	"context"
	"errors"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type portableStub struct{ event string }

func (portableStub) Targets() []common.Target { return nil }

func (portableStub) Invoke(context.Context, common.Env, common.Target, common.Event) (common.Output, error) {
	return nil, errors.New("unresolved")
}
