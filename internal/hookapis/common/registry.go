package common

import "slices"

// Registry holds the Agents, their Doctors and their Runners in the order
// registered. The zero Registry holds none.
type Registry struct {
	agents  []Agent
	doctors []Doctor
	runners []Runner
}

// Register appends one agent with its Runner and its Doctor. settings is the
// Doctor's Settings; nil reports none.
func (r *Registry) Register(a Agent, failClosedExit int, settings func(file JSONObject) []Diagnosis) {
	r.agents = append(r.agents, a)
	r.runners = append(r.runners, Runner{Agent: a.Name, FailClosedExit: failClosedExit})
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

// Runners returns the runners in the order added.
func (r *Registry) Runners() []Runner {
	return slices.Clone(r.runners)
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
