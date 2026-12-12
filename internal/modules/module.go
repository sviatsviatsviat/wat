package modules

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Module adds the checks and hooks of one module, under its name and subject to
// its switch. Registrar.Module makes it.
type Module struct {
	to   Collector
	name string
	on   bool
}

// AddCheck adds the check "<module>.<name>", which is enabled if both enabled
// and the module's switch are on.
func (m Module) AddCheck(enabled bool, name, summary string, run func(ctx context.Context, repo *checksapi.Repo) error) {
	m.to.AddCheck(m.on && enabled, checksapi.New(m.name, name, summary, run))
}

// AddHook adds hooks, in order, unless the module is off.
func (m Module) AddHook(hooks ...common.Hook) {
	if !m.on {
		return
	}
	for _, h := range hooks {
		m.to.AddHook(m.name, h)
	}
}
