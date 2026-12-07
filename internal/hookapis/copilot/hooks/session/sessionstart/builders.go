package sessionstart

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
)

// Output is the response for sessionStart events. A nil value is a no-op.
type Output = *common.ContextOutput

// Context returns a sessionStart result that adds text to the model's context.
func Context(text string) Output {
	return common.NewContextOutput(text, event.EncodeAdditionalContext)
}
