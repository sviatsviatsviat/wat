package pretooluse

// Output is the response for PreToolUse events.
// Construct via Ask. A nil value is a no-op.
type Output struct {
	reason string
}
