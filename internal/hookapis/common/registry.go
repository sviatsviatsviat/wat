package common

// Registry holds the Manifests of the agents wat supports, in the order they
// were added. The composition root creates it and hands it to each agent's
// Register, which adds the agent's Manifest; nothing registers itself. The zero
// Registry holds no agent.
type Registry struct {
	manifests []Manifest
}

// Add appends the Manifest of one agent.
func (r *Registry) Add(m Manifest) {
	r.manifests = append(r.manifests, m)
}

// Adopt returns the native hooks that run h, one for each agent that adopts it,
// in the order the agents were added, as one Group. The Group is empty when no
// agent adopts h, as for a hook that is already native.
func (r *Registry) Adopt(h Hook) Group {
	var g Group
	for _, m := range r.manifests {
		if native, ok := m.Adopt(h); ok {
			g = append(g, native)
		}
	}
	return g
}
