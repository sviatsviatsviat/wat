package runtime

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Dialect is the internal/run router name for Cursor hooks.
const Dialect = "cursor"

// Decode error sentinels for stable error handling across packages.
var (
	// ErrEmptyPayload indicates stdin was empty.
	ErrEmptyPayload = errors.New("cursor: empty payload")
	// ErrEventNameRequired indicates the payload omitted hook_event_name.
	ErrEventNameRequired = errors.New("cursor: decode: event name required (hook_event_name is required)")
	// ErrDecodePayload indicates JSON parsing of the hook payload failed.
	ErrDecodePayload = errors.New("cursor: decode payload")
)

// Codec is the one decoder registry and error wrapper of this agent. Event
// packages decode with it, and the agent root installs it for registration.
var Codec = hookkit.NewCodec(Dialect, ErrEmptyPayload, ErrDecodePayload, ErrEventNameRequired)
