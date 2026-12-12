package portable

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/tools"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portabletools "github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
)

func envelope(env event.Envelope, name string) model.Envelope {
	return model.NewEnvelope(runtime.Dialect, name, env.SessionID, env.Cwd, env.TranscriptPath)
}

func toolCall(native string, in tools.Input) *model.ToolCall {
	// Copilot's edit tools use other field and tool names (old_str,
	// str_replace_editor, apply_patch) than the portable model reads, so edits
	// are normalized.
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
