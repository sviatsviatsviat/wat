package common

import (
	"slices"
	"strings"
)

// Registry holds the Agents and their Doctors in the order registered, and their
// Runners by name. The zero Registry holds none.
type Registry struct {
	agents  []Agent
	doctors []Doctor
	runners map[string]Runner
}

// Register adds an agent. failClosedExit is the exit code that makes it deny
// when wat or a hook fails; settings are its Doctor's, nil for none.
func (r *Registry) Register(a Agent, failClosedExit int, settings func(file JSONObject) []Diagnosis) {
	r.agents = append(r.agents, a)
	if r.runners == nil {
		r.runners = map[string]Runner{}
	}
	r.runners[strings.ToLower(a.Name)] = Runner{agent: a.Name, failClosedExit: failClosedExit}
	r.doctors = append(r.doctors, Doctor{Agent: a.Name, Config: a.Config, Settings: settings})
}

// Agents returns the agents in the order added.
func (r *Registry) Agents() []Agent {
	return slices.Clone(r.agents)
}

// Doctors returns the doctors in the order added.
func (r *Registry) Doctors() []Doctor {
	return slices.Clone(r.doctors)
}

// Runner returns the Runner of the agent name, ignoring case, and whether one is
// registered.
func (r *Registry) Runner(name string) (Runner, bool) {
	runner, ok := r.runners[strings.ToLower(name)]
	return runner, ok
}

// Adopt returns the Group of native hooks that run h, in agent order. It is
// empty when no agent adopts h, as for a native hook.
func (r *Registry) Adopt(h Hook) Group {
	var g Group
	for _, a := range r.agents {
		if native, ok := a.Manifest.Adopt(h); ok {
			g = append(g, native)
		}
	}
	return g
}
