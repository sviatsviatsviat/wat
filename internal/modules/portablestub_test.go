package modules

import (
	"context"
	"errors"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// portableStub has the unresolved behavior of a portable event.
type portableStub struct{ event string }

func (portableStub) Targets() []common.Target { return nil }

func (portableStub) Invoke(context.Context, common.Env, common.Target, common.Event) (common.Output, error) {
	return nil, errors.New("unresolved")
}
