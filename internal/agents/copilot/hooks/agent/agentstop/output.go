package agentstop

// Output is the response for AgentStop and SubagentStop events.
// Construct via the builders in this package. A nil value is a no-op.
type Output struct {
	reason string
}
