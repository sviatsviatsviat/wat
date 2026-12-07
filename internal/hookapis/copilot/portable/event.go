package portable

import (
	"encoding/json"

	sdkcopilot "github.com/sviatsviatsviat/wat/internal/hookapis/copilot"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/tools"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portabletools "github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
)

func envelope(env sdkcopilot.Envelope, name string) model.Envelope {
	return model.Envelope{
		Agent:          sdkcopilot.Dialect,
		Name:           name,
		Session:        env.SessionID,
		Cwd:            env.Cwd,
		TranscriptPath: env.TranscriptPath,
	}
}

// toolCall returns the portable tool call for the native tool name and input of
// a Copilot tool event. The portable tools model reads an edit by the field
// names path, content, old_string and new_string and by the tool name edit,
// while Copilot's edit tools may send old_str, new_str, file_text or file_path
// and may be named str_replace_editor or apply_patch. For those tools the call
// is named edit and its input is the native input with the portable fields
// added from Copilot's own normalization, so that Raw still carries every
// native field. A patch (apply_patch) has no portable field and stays only in
// Raw.
func toolCall(native string, in tools.Input) *model.ToolCall {
	raw := in.Raw()
	edit, ok := in.AsEdit()
	if !ok || !in.HasRaw() {
		return model.NewToolCall(native, raw, "")
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return model.NewToolCall(native, raw, "")
	}
	for key, value := range map[string]string{"path": edit.Path, "content": edit.Content, "old_string": edit.OldString, "new_string": edit.NewString} {
		if value == "" {
			continue
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return model.NewToolCall(native, raw, "")
		}
		fields[key] = encoded
	}
	portableRaw, err := json.Marshal(fields)
	if err != nil {
		return model.NewToolCall(native, raw, "")
	}
	call := model.NewToolCall(native, portableRaw, "")
	call.Name = portabletools.ToolEdit
	call.Input = portabletools.NewInput(portabletools.ToolEdit, native, portableRaw)
	return call
}
