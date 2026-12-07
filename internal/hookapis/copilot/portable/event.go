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

// toolCall returns the portable tool call for the native tool name and input of
// a Copilot tool event. The portable tools model reads an edit by the field
// names path, content, old_string and new_string and by the tool name edit,
// while Copilot's edit tools may send old_str, new_str, file_text or file_path
// and may be named str_replace_editor or apply_patch. For those tools the call
// is named edit and its input is built from Copilot's own normalization. A
// patch (apply_patch) has no portable field and is dropped.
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
