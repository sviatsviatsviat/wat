package common

import (
	"maps"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Registry holds Doctors and Installers in the order registered, and Runners
// and Adapters by name. The zero Registry holds none.
type Registry struct {
	doctors    []Doctor
	installers []agentInstaller
	runners    map[string]Runner
	adapters   map[string]Adapter
}

// Register adds an agent, name being its --agent value. failClosedExit makes it
// deny when wat or a hook fails; settings are its Doctor's, nil for none.
func (r *Registry) Register(name string, adapter Adapter, config hooks.HookConfig, failClosedExit int, settings func(file hooks.JSONObject) []Diagnosis) {
	if r.runners == nil {
		r.runners = map[string]Runner{}
		r.adapters = map[string]Adapter{}
	}
	r.runners[strings.ToLower(name)] = agentRunner{failClosedExit: failClosedExit}.run
	r.adapters[strings.ToLower(name)] = adapter
	r.doctors = append(r.doctors, Doctor{Agent: name, Config: config, Settings: settings})
	r.installers = append(r.installers, agentInstaller{agent: name, config: config})
}

// Adapters returns the adapter of each agent, under its lower-case name. Each
// call returns a new map that the caller may modify.
func (r *Registry) Adapters() map[string]Adapter {
	return maps.Clone(r.adapters)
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
