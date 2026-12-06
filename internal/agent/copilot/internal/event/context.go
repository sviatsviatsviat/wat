package event

import (
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// EncodeAdditionalContext renders {"additional_context": ...} Copilot stdout JSON.
func EncodeAdditionalContext(context string) ([]byte, int, error) {
	if context == "" {
		return nil, 0, nil
	}
	out := map[string]any{"additional_context": context}
	return hookkit.EncodeJSON(out, 0)
}
