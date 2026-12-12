package common

// Registry holds the agents' Manifests in the order added; each agent's
// Register adds its own. The zero Registry holds no agent.
type Registry struct {
	manifests []Manifest
}

// Add appends the Manifest of one agent.
func (r *Registry) Add(m Manifest) {
	r.manifests = append(r.manifests, m)
}

// Adopt returns the Group of native hooks that run h, in agent order. It is
// empty when no agent adopts h, as for a native hook.
func (r *Registry) Adopt(h Hook) Group {
	var g Group
	for _, m := range r.manifests {
		if native, ok := m.Adopt(h); ok {
			g = append(g, native)
		}
	}
	return g
}
