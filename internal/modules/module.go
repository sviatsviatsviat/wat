package modules

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Module adds the checks and hooks of one module to a Registrar, under its name
// and subject to its switch. Open makes it.
type Module struct {
	registrar Registrar
	name      string
	on        bool
}

// Open binds the object name of .wat.json over defaults and returns the merged
// settings, with the Module of that name.
func Open[S interface{ On() bool }](r Registrar, name string, defaults S) (*S, Module) {
	s := defaults
	r.BindSettings(name, &s)
	return &s, Module{registrar: r, name: name, on: s.On()}
}

// AddCheck adds the check "<module>.<name>", which is enabled if both enabled
// and the module's switch are on.
func (m Module) AddCheck(enabled bool, name, summary string, run func(ctx context.Context, repo *checksapi.Repo) error) {
	m.registrar.AddCheck(m.on && enabled, checksapi.New(m.name, name, summary, run))
}

// AddHook adds hooks, in order, unless the module is off.
func (m Module) AddHook(hooks ...common.Hook) {
	if !m.on {
		return
	}
	for _, h := range hooks {
		m.registrar.AddHook(m.name, h)
	}
}
