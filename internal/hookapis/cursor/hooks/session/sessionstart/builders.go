package sessionstart

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for SessionStart events. A nil value is a no-op.
type Output = *common.ContextOutput

// Context returns a sessionStart result that adds text to the model's context.
func Context(text string) Output {
	return common.NewContextOutput(text, encodeContext)
}

func encodeContext(text string) ([]byte, int, error) {
	return common.EncodeStringField("additional_context", text)
}
