package common

// Agent is what one agent's Register adds to a Registry.
type Agent struct {
	// Name is the agent in --agent flags, Targets and installed commands.
	Name string
	// Manifest adapts portable hooks to the agent.
	Manifest Manifest
	// FailClosedExit is the exit code that makes the agent deny when wat or a hook
	// fails.
	FailClosedExit int
	// Config reads and rewrites the agent's hook config file.
	Config HookConfig
	// Doctor is the agent's handler for wat doctor.
	Doctor Doctor
}

// WithDoctor returns a with the Doctor of its Name and Config. settings is the
// Doctor's Settings, nil for an agent that no setting turns hooks off for.
func (a Agent) WithDoctor(settings func(file JSONObject) []Finding) Agent {
	a.Doctor = Doctor{Agent: a.Name, Config: a.Config, Settings: settings}
	return a
}
