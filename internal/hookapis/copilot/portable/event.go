package portable

import (
	"encoding/json"

	sdkcopilot "github.com/sviatsviatsviat/wat/internal/hookapis/copilot"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/tools"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portabletools "github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
)

func envelope(env sdkcopilot.Envelope, name string) model.Envelope {
	return model.NewEnvelope(sdkcopilot.Dialect, name, env.SessionID, env.Cwd, env.TranscriptPath)
}

// toolCall returns the portable tool call for a Copilot tool event. Copilot's
// edit tools may send old_str, new_str, file_text or file_path, and be named
// str_replace_editor or apply_patch; those calls are named edit, with input
// from Copilot's normalization. An apply_patch patch has no portable field and
// is dropped.
func toolCall(native string, in tools.Input) *model.ToolCall {
	call := model.NewToolCall(native, in.Raw(), "")
	edit, ok := in.AsEdit()
	if !ok || !in.HasRaw() {
		return call
	}
	raw, err := json.Marshal(portabletools.EditInput{Path: edit.Path, Content: edit.Content, OldString: edit.OldString, NewString: edit.NewString})
	if err != nil {
		return call
	}
	call.Name = portabletools.ToolEdit
	call.Input = portabletools.NewInput(portabletools.ToolEdit, raw)
	return call
}
