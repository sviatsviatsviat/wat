package event

import (
	"encoding/json"
	"fmt"
)

// SuccessExit is exit code 0 for successful encode and no-op responses.
const SuccessExit = 0

// BlockExit is exit code 2 for Claude command-hook blocking. Claude ignores stdout
// JSON on this exit and feeds stderr to the model.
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
