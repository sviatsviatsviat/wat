package event

import (
	"encoding/json"
	"fmt"
)

const successExit = 0

const blockExit = 2

// FailClosedExit makes Claude deny when the runner fails: exit 2 blocks and
// gives the model stderr, not stdout, while exit 1 proceeds. See
// https://code.claude.com/docs/en/hooks.md.
const FailClosedExit = blockExit

// MarshalHookOutput builds Claude stdout JSON from top-level and hookSpecificOutput maps.
func MarshalHookOutput(eventName string, fill func(top, hso map[string]any)) ([]byte, int, error) {
	if eventName == "" {
		return nil, successExit, fmt.Errorf("claude: encode: empty event name")
	}
	top, hso := map[string]any{}, map[string]any{}
	fill(top, hso)
	if len(hso) > 0 {
		hso["hookEventName"] = eventName
		top["hookSpecificOutput"] = hso
	}
	if len(top) == 0 {
		return nil, successExit, nil
	}
	b, err := json.Marshal(top)
	return b, successExit, err
}
