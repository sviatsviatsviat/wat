package event

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// EncodeAdditionalContext renders {"additional_context": ...} Copilot stdout JSON.
func EncodeAdditionalContext(context string) ([]byte, int, error) {
	return common.EncodeStringField("additional_context", context)
}
