package common

import "slices"

// Registry holds the Agents and their Doctors in the order added; each agent's
// Register adds its own. The zero Registry holds neither.
type Registry struct {
	agents  []Agent
	doctors []Doctor
}

// Add appends one agent.
func (r *Registry) Add(a Agent) {
	r.agents = append(r.agents, a)
}

// Agents returns the agents in the order added.
func (r *Registry) Agents() []Agent {
	return slices.Clone(r.agents)
}

// AddDoctor appends the Doctor of one agent.
func (r *Registry) AddDoctor(d Doctor) {
	r.doctors = append(r.doctors, d)
}

// Doctors returns the doctors in the order added.
func (r *Registry) Doctors() []Doctor {
	return slices.Clone(r.doctors)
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
