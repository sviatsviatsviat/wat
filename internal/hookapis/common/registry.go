package common

import "slices"

// Registry holds the Agents in the order added; each agent's Register adds its
// own. The zero Registry holds no agent.
type Registry struct {
	agents []Agent
}

// Add appends one agent.
func (r *Registry) Add(a Agent) {
	r.agents = append(r.agents, a)
}

// Agents returns the agents in the order added.
func (r *Registry) Agents() []Agent {
	return slices.Clone(r.agents)
}

// Doctors returns the Doctor of every agent, in the order added.
func (r *Registry) Doctors() []Doctor {
	var out []Doctor
	for _, a := range r.agents {
		out = append(out, a.Doctor)
	}
	return out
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
