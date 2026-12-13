package common

import (
	"context"
	"fmt"
)

// ModuleHook is a module's hook, portable or native; its error names the module
// and event.
type ModuleHook struct {
	// Module is the name of the module that added the hook.
	Module string
	// Hook is the hook the module added, or its native one once adapted.
	Hook
}

// Invoke invokes the hook and prefixes its error with the module and the
// native event of target: "module <Module>: <event>: <error>".
func (h ModuleHook) Invoke(ctx context.Context, env Env, target Target, event Event) (Output, error) {
	out, err := h.Hook.Invoke(ctx, env, target, event)
	if err != nil {
		return nil, fmt.Errorf("module %s: %s: %w", h.Module, target.Event, err)
	}
	return out, nil
}

func adapt(m PortableAdapter, h Hook) (Hook, bool) {
	// A PortableAdapter sees the hook as its module wrote it, and so knows no modules.
	wrapped, isModule := h.(ModuleHook)
	if !isModule {
		return m(h)
	}
	native, ok := m(wrapped.Hook)
	if !ok {
		return nil, false
	}
	return ModuleHook{Module: wrapped.Module, Hook: native}, true
}
