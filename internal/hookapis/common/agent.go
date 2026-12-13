package common

// Agent is what one agent's Register adds to a Registry.
type Agent struct {
	// Name is the agent in --agent flags, Targets and installed commands.
	Name string
	// PortableAdapter adapts portable hooks to the agent.
	PortableAdapter PortableAdapter
	// Config reads and rewrites the agent's hook config file.
	Config HookConfig
}
