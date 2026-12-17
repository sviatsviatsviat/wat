package common

import (
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Registry holds Doctors, Installers and Adapters in the order registered, and
// Runners by name. The zero Registry holds none.
type Registry struct {
	doctors    []Doctor
	installers []agentInstaller
	runners    map[string]Runner
	adapters   []hooks.Adapter
}

// Register adds agent name (its --agent value) with its events' decoders and
// responders. failClosedExit makes it deny when wat or a hook fails; settings is
// its Doctor's, nil for none.
func (r *Registry) Register(name string, config hooks.HookConfig, failClosedExit int, settings func(file hooks.JSONObject) []Diagnosis, decoders map[hooks.Target]hooks.Decoder, responders map[hooks.Target]hooks.Responder) {
	if r.runners == nil {
		r.runners = map[string]Runner{}
	}
	r.runners[strings.ToLower(name)] = agentRunner{failClosedExit: failClosedExit, decoders: decoders, responders: responders}.run
	r.doctors = append(r.doctors, Doctor{Agent: name, Config: config, Settings: settings})
	r.installers = append(r.installers, agentInstaller{agent: name, config: config})
}

// RegisterAdapter adds a, whatever agents are registered.
func (r *Registry) RegisterAdapter(a hooks.Adapter) {
	r.adapters = append(r.adapters, a)
}

// Adapters returns the adapters in the order registered. Each
// call returns a new slice that the caller may modify.
func (r *Registry) Adapters() []hooks.Adapter {
	return slices.Clone(r.adapters)
}

// Doctors returns the doctors in the order added.
func (r *Registry) Doctors() []Doctor {
	return slices.Clone(r.doctors)
}

// Installers returns the installer for name, ignoring case, and whether it
// exists. An empty name returns all installers in registration order and true.
func (r *Registry) Installers(name string) ([]Installer, bool) {
	if name == "" {
		installers := make([]Installer, len(r.installers))
		for i, installer := range r.installers {
			installers[i] = installer.install
		}
		return installers, true
	}
	for _, installer := range r.installers {
		if strings.EqualFold(installer.agent, name) {
			return []Installer{installer.install}, true
		}
	}
	return nil, false
}

// Runner returns the Runner of the agent name, ignoring case, and whether one is
// registered.
func (r *Registry) Runner(name string) (Runner, bool) {
	runner, ok := r.runners[strings.ToLower(name)]
	return runner, ok
}
