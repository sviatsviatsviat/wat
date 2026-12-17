package claude

import (
	"encoding/json"
	"fmt"
)

const successExit = 0

func marshalHookOutput(eventName string, fill func(top, hso map[string]any)) ([]byte, int, error) {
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
