package adapt

import (
	"context"
	"errors"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
)

// Unresolved provides the zero-value hook behavior before a manifest binds a
// portable handler to native targets.
type Unresolved struct{}

// Targets returns nil because the agent's manifest supplies the native targets.
func (Unresolved) Targets() []hookkit.Target { return nil }

// Invoke returns an error because only a resolved native hook can run.
func (Unresolved) Invoke(context.Context, module.Env, hookkit.Target, hookkit.Event) (hookkit.Output, error) {
	return nil, errors.New("portable hook is not resolved to an agent")
}
