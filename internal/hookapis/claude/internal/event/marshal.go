package event

import (
	"encoding/json"
	"fmt"
)

// SuccessExit is exit code 0 for successful encode and no-op responses.
const SuccessExit = 0

// HandlerErrorExit is exit code 1 for mux processing failures (read/decode/handler/encode/write errors).
// Claude Code treats exit 1 as a non-blocking error (fail-open) for most events;
// WorktreeCreate is the documented exception where any non-zero exit fails creation.
const HandlerErrorExit = 1

// BlockExit is exit code 2 for Claude command-hook blocking. Claude ignores stdout
// JSON on this exit and feeds stderr to the model; use only for events that cannot
// express the same deny via JSON decision fields (TeammateIdle, TaskCreated,
// TaskCompleted). Prefer exit 0 with decision:"block" elsewhere.
const BlockExit = 2

// FailClosedExit is the exit code a runner uses to make Claude deny when the
// runner itself fails: exit 2 is a blocking error, whereas exit 1 is
// non-blocking and lets the operation proceed. See
// https://code.claude.com/docs/en/hooks.md.
const FailClosedExit = BlockExit

// MarshalHookOutput builds Claude stdout JSON from top-level and hookSpecificOutput maps.
func MarshalHookOutput(eventName string, fill func(top, hso map[string]any)) ([]byte, int, error) {
	if eventName == "" {
		return nil, SuccessExit, fmt.Errorf("claude: encode: empty event name")
	}
	top, hso := map[string]any{}, map[string]any{}
	fill(top, hso)
	if len(hso) > 0 {
		hso["hookEventName"] = eventName
		top["hookSpecificOutput"] = hso
	}
	if len(top) == 0 {
		return nil, SuccessExit, nil
	}
	b, err := json.Marshal(top)
	return b, SuccessExit, err
}

// ApplyAdditionalContext adds non-empty model context to hookSpecificOutput.
func ApplyAdditionalContext(hso map[string]any, context string) {
	if context != "" {
		hso["additionalContext"] = context
	}
}

// MarshalCommonOutput fills the response's shared fields before applying its
// field-specific encoder.
func MarshalCommonOutput(name string, common Common, fill func(top, hso map[string]any)) ([]byte, int, error) {
	return MarshalHookOutput(name, func(top, hso map[string]any) {
		ApplyCommon(top, common)
		fill(top, hso)
	})
}

// MarshalEnvOutput persists session variables before encoding the output. A
// write error returns no body and uses SuccessExit as the response status.
func MarshalEnvOutput(name string, common Common, fill func(top, hso map[string]any), env map[string]string, write func(map[string]string) error) ([]byte, int, error) {
	if err := write(env); err != nil {
		return nil, SuccessExit, err
	}
	return MarshalCommonOutput(name, common, fill)
}
