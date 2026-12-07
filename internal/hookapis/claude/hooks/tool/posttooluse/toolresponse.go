package posttooluse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type toolResponse struct {
	eventName         string
	context           string
	updatedToolOutput any
}

func (f toolResponse) response() output {
	return output{common.ResponseState[output, toolResponse]{Fields: f}}
}

// EncodeFields renders this output as Claude Code stdout JSON.
func (f toolResponse) EncodeFields() ([]byte, int, error) {
	return event.MarshalHookOutput(f.eventName, func(_, hso map[string]any) {
		event.ApplyAdditionalContext(hso, f.context)
		if f.updatedToolOutput != nil {
			hso["updatedToolOutput"] = f.updatedToolOutput
		}
	})
}

// MergeFields folds the response fields for this event.
func (f toolResponse) MergeFields(b toolResponse) (common.Output, []string, error) {
	updatedToolOutput, w := common.TakeLastAny("updatedToolOutput", f.updatedToolOutput, b.updatedToolOutput)
	return toolResponse{
		eventName:         f.eventName,
		context:           common.JoinContextStrings(f.context, b.context),
		updatedToolOutput: updatedToolOutput,
	}.response(), common.Warnings(w), nil
}
