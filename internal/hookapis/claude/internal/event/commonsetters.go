package event

// CommonSetters exposes fluent updates to Claude's shared response fields.
// Each method returns a copy of the complete response O.
type CommonSetters[F, O any] interface {
	commonResponse() (Common, F)
	// WithContinue controls whether Claude continues the session.
	WithContinue(bool) O
	// WithStopReason explains why the session stopped.
	WithStopReason(string) O
	// WithSuppressOutput suppresses the hook's stdout when true.
	WithSuppressOutput(bool) O
	// WithSystemMessage sets a user-visible message.
	WithSystemMessage(string) O
	// WithTerminalSequence sets Claude's allowlisted OSC terminal sequence.
	WithTerminalSequence(string) O
}
