package runtime

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Dialect is the internal/run router name for Claude Code hooks.
const Dialect = "claude"

// Decode error sentinels for stable error handling across packages.
var (
	// ErrEmptyPayload indicates stdin was empty.
	ErrEmptyPayload = errors.New("claude: empty payload")
	// ErrDecodePayload indicates JSON parsing of the hook payload failed.
	ErrDecodePayload = errors.New("claude: decode payload")
	// ErrEventNameRequired indicates the payload omitted hook_event_name.
	ErrEventNameRequired = errors.New("claude: decode: event name required (hook_event_name is required)")
)

// Codec is the one decoder registry and error wrapper of this agent. Event
// packages decode with it, and the agent root installs it for registration.
var Codec = hookkit.NewCodec(Dialect, ErrEmptyPayload, ErrDecodePayload, ErrEventNameRequired)
