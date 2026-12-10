package modules

import (
	"context"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Hook is a hook of a module as the Registry holds it: its error names the
// module and the native event, so that wat hook can say which hook failed
// without knowing modules.
type Hook struct {
	// Module is the name of the module that added the hook.
	Module string
	// Hook is the hook the module added, after the agents adopted it.
	common.Hook
}

// Invoke invokes the hook and prefixes its error with the module and the
// native event of target: "module <Module>: <event>: <error>".
func (h Hook) Invoke(ctx context.Context, env common.Env, target common.Target, event common.Event) (common.Output, error) {
	out, err := h.Hook.Invoke(ctx, env, target, event)
	if err != nil {
		return nil, fmt.Errorf("module %s: %s: %w", h.Module, target.Event, err)
	}
	return out, nil
}
