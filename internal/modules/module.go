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

// AddHook adds, in order, the native hooks that each agent's adapter makes of
// the portable hooks, unless the module is off. A hook that no adapter supports
// is dropped.
func (m Module) AddHook(hooks ...common.Hook) {
	if !m.on {
		return
	}
	for agent, adapt := range m.registry.adapters {
		for _, h := range hooks {
			m.registry.hooks[agent] = append(m.registry.hooks[agent], adapt(h)...)
		}
	}
}
