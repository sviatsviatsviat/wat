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
	r.runners[strings.ToLower(a.Name)] = agentRunner{adapter: a.PortableAdapter, failClosedExit: failClosedExit}.run
	r.doctors = append(r.doctors, Doctor{Agent: a.Name, PortableAdapter: a.PortableAdapter, Config: a.Config, Settings: settings})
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
