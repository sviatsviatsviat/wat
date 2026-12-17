package event

// ToolInvocation contains the native envelope and input fields shared by
// Copilot tool hooks.
type ToolInvocation struct {
	Envelope
	ToolFields
}
