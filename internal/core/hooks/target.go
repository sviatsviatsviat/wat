package hooks

// Target is one event a hook can receive. The agent that owns it registers how
// it decodes and responds to the event under it.
type Target struct {
	// Agent is the dialect of the event, for example "claude": the agent
	// package's dialect constant, or the portable model's. It is never empty.
	Agent string
	// Event is the dialect's own name of the event, such as "PreToolUse". For a
	// native event it equals the name the agent reported.
	Event string
}
