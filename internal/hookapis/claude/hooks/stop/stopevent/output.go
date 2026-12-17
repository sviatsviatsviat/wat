package stopevent

// Output is the response for Stop and SubagentStop events.
// Construct via the builders in this package. A nil value is a no-op.
type Output struct {
	eventName string
	reason    string
}
