package modules

import "github.com/sviatsviatsviat/wat/internal/settings"

// Registrar is what a module's Register function registers with, through the
// Module that its Module method returns.
type Registrar struct {
	config settings.Config
	to     Collector
}

// NewRegistrar returns a Registrar that binds the settings of modules from
// config and adds what they register to to.
func NewRegistrar(config settings.Config, to Collector) Registrar {
	return Registrar{config: config, to: to}
}

// Module binds the object name of .wat.json over defaults and returns the merged
// settings, with the Module of that name.
func (r Registrar) Module[S interface{ On() bool }](name string, defaults S) (*S, Module) {
	s := defaults
	r.config.BindSettings(name, &s)
	return &s, Module{to: r.to, name: name, on: s.On()}
}
