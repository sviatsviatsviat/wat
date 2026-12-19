package portablecopilot

import (
	"encoding/json"

	adaptercommon "github.com/sviatsviatsviat/wat/internal/adapters/common"
	"github.com/sviatsviatsviat/wat/internal/agents/common"
	"github.com/sviatsviatsviat/wat/internal/agents/copilot"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func envelope(env copilot.Envelope, target hooks.Target) portable.Envelope {
	return portable.NewEnvelope(copilot.Dialect, target.Event, env.SessionID, env.Cwd, env.TranscriptPath)
}

func toolCall(native string, in common.Input) *portable.ToolCall {
	// Copilot's edit tools use other field and tool names (old_str,
	// str_replace_editor, apply_patch) than the portable model reads, so edits
	// are normalized.
	call := portable.NewToolCall(native, in.Raw(), "")
	edit, ok := copilot.AsEditInput(in)
	if !ok || !in.HasRaw() {
		return call
	}
	raw, err := json.Marshal(portable.EditInput{Path: edit.Path, Content: edit.Content, OldString: edit.OldString, NewString: edit.NewString})
	if err != nil {
		return call
	}
	call.Name = portable.ToolEdit
	call.Input = portable.NewToolInput(portable.ToolEdit, raw)
	return call
}

func toolEvent[E adaptercommon.ToolEventType](env copilot.Envelope, target hooks.Target, f copilot.ToolFields) *E {
	return adaptercommon.ToolEvent[E](envelope(env, target), toolCall(f.NativeToolName(), f.Input()))
}
