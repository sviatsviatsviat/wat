package modules

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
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
func (m Module) AddCheck(enabled bool, name, summary string, run func(ctx context.Context, repo *checksapi.Repo) error) {
	if m.on && enabled {
		m.registry.checks = append(m.registry.checks, checksapi.New(m.name, name, summary, run))
	}
}

// AddHook adds hooks, in order, unless the module is off.
func (m Module) AddHook(hooks ...common.Hook) {
	if !m.on {
		return
	}
	for _, h := range hooks {
		m.registry.addHook(m.name, h)
	}
}
