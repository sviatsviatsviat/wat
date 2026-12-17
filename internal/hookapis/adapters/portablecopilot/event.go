package portablecopilot

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/tools"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portabletools "github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
)

func envelope(env event.Envelope, target common.Target) model.Envelope {
	return model.NewEnvelope(runtime.Dialect, target.Event, env.SessionID, env.Cwd, env.TranscriptPath)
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
