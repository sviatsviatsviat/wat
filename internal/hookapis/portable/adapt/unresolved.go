package adapt

import (
	"context"
	"errors"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Unresolved is embedded by a portable hook, which targets no native event and
// cannot be invoked.
type Unresolved struct{}

// Targets returns nil.
func (Unresolved) Targets() []common.Target { return nil }

// Invoke returns an error because only a resolved native hook can run.
func (Unresolved) Invoke(context.Context, common.Env, common.Target, common.Event) (common.Output, error) {
	return nil, errors.New("portable hook is not resolved to an agent")
}
