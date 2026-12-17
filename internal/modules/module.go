package modules

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Module adds the checks and hooks of one module, under its name and subject to
// its switch. Registry.Module makes it.
type Module struct {
	registry *Registry
	name     string
	on       bool
}

// AddCheck adds the check "<module>.<name>" if both enabled and the module's
// switch are on. A check that is off is, to wat check, one that does not exist.
func (m Module) AddCheck(enabled bool, name, summary string, run func(ctx context.Context, repo *checks.Repo) error) {
	if m.on && enabled {
		m.registry.checks = append(m.registry.checks, checks.New(m.name, name, summary, run))
	}
}

// AddHook adds each hook for its own target, then the hooks the adapters from
// its agent make of it, unless the module is off.
func (m Module) AddHook(hooks ...common.Hook) {
	if !m.on {
		return
	}
	for _, h := range hooks {
		m.registry.addHook(h)
		for _, adapter := range m.registry.adapters[h.Target.Agent] {
			for _, adapted := range adapter.Adapt(h) {
				m.registry.addHook(adapted)
			}
		}
	}
}
