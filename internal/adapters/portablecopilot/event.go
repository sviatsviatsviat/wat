package portablecopilot

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/agents/common"
	"github.com/sviatsviatsviat/wat/internal/agents/copilot"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/model"
	portabletools "github.com/sviatsviatsviat/wat/internal/agents/portable/tools"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func envelope(env copilot.Envelope, target hooks.Target) model.Envelope {
	return model.NewEnvelope(copilot.Dialect, target.Event, env.SessionID, env.Cwd, env.TranscriptPath)
}

func toolCall(native string, in common.Input) *model.ToolCall {
	// Copilot's edit tools use other field and tool names (old_str,
	// str_replace_editor, apply_patch) than the portable model reads, so edits
	// are normalized.
	call := model.NewToolCall(native, in.Raw(), "")
	edit, ok := copilot.AsEditInput(in)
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
