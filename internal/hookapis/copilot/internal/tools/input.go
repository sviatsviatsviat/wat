package tools

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Input is the tool input payload on a Copilot hook event.
type Input struct {
	common.Input
}

// NewInput returns an Input bound to the native tool name and raw JSON.
// It panics if both tool and raw are empty.
func NewInput(tool string, raw json.RawMessage) Input {
	return Input{Input: common.NewInput(tool, raw)}
}

// AsAskUser returns the ask_user tool input when this payload is for ask_user or AskUserQuestion.
func (in Input) AsAskUser() (AskUserInput, bool) {
	return common.AsFold[AskUserInput](in.Input, ToolAskUser, ToolAskUserQuestionClaude)
}

// AsBash returns the bash tool input when this payload is for a shell tool
// (bash, powershell, or shell; case-insensitive).
func (in Input) AsBash() (BashInput, bool) {
	return common.AsFold[BashInput](in.Input, ToolBash, ToolPowerShell, ToolShell)
}

// AsCreate returns the create tool input when this payload is for create or Write.
// Claude-format Write payloads may use file_path instead of path.
func (in Input) AsCreate() (CreateInput, bool) {
	if !toolNameFold(in.Name(), ToolCreate, ToolWrite) {
		return CreateInput{}, false
	}
	if !in.HasRaw() {
		return CreateInput{}, true
	}
	var wire struct {
		Path     string `json:"path"`
		FilePath string `json:"file_path"`
		Content  string `json:"content"`
	}
	if json.Unmarshal(in.Raw(), &wire) != nil {
		return CreateInput{}, false
	}
	return CreateInput{
		Path:    firstNonEmpty(wire.Path, wire.FilePath),
		Content: wire.Content,
	}, true
}

// AsEdit returns the edit tool input when this payload is for edit, Edit,
// str_replace_editor, or apply_patch. Claude-format and text-editor field
// aliases are normalized onto this struct.
func (in Input) AsEdit() (EditInput, bool) {
	if !toolNameFold(in.Name(), ToolEdit, ToolEditClaude, ToolStrReplaceEditor, ToolApplyPatch) {
		return EditInput{}, false
	}
	if !in.HasRaw() {
		return EditInput{}, true
	}
	var wire struct {
		Path      string `json:"path"`
		FilePath  string `json:"file_path"`
		Content   string `json:"content"`
		FileText  string `json:"file_text"`
		OldString string `json:"old_string"`
		NewString string `json:"new_string"`
		OldStr    string `json:"old_str"`
		NewStr    string `json:"new_str"`
		Patch     string `json:"patch"`
	}
	if json.Unmarshal(in.Raw(), &wire) != nil {
		return EditInput{}, false
	}
	return EditInput{
		Path:      firstNonEmpty(wire.Path, wire.FilePath),
		Content:   firstNonEmpty(wire.Content, wire.FileText),
		OldString: firstNonEmpty(wire.OldString, wire.OldStr),
		NewString: firstNonEmpty(wire.NewString, wire.NewStr),
		Patch:     wire.Patch,
	}, true
}

// AsGlob returns the glob tool input when this payload is for glob or Glob.
func (in Input) AsGlob() (GlobInput, bool) {
	return common.AsFold[GlobInput](in.Input, ToolGlob, ToolGlobClaude)
}

// AsGrep returns the grep tool input when this payload is for grep, rg, or Grep.
func (in Input) AsGrep() (GrepInput, bool) {
	return common.AsFold[GrepInput](in.Input, ToolGrep, ToolGrepClaude, ToolRG)
}

// AsTask returns the task tool input when this payload is for task, Task, or Agent.
func (in Input) AsTask() (TaskInput, bool) {
	return common.AsFold[TaskInput](in.Input, ToolTask, ToolTaskClaude, ToolAgentClaude)
}

// AsUpdateTodo returns the update_todo tool input when this payload is for
// update_todo or TodoWrite.
func (in Input) AsUpdateTodo() (UpdateTodoInput, bool) {
	return common.AsFold[UpdateTodoInput](in.Input, ToolUpdateTodo, ToolTodoWriteClaude)
}

// AsView returns the view tool input when this payload is for view or Read.
// Claude-format Read payloads may use file_path instead of path.
func (in Input) AsView() (ViewInput, bool) {
	if !toolNameFold(in.Name(), ToolView, ToolRead) {
		return ViewInput{}, false
	}
	if !in.HasRaw() {
		return ViewInput{}, true
	}
	var wire struct {
		Path     string `json:"path"`
		FilePath string `json:"file_path"`
		Offset   int    `json:"offset"`
		Limit    int    `json:"limit"`
	}
	if json.Unmarshal(in.Raw(), &wire) != nil {
		return ViewInput{}, false
	}
	return ViewInput{
		Path:   firstNonEmpty(wire.Path, wire.FilePath),
		Offset: wire.Offset,
		Limit:  wire.Limit,
	}, true
}

// AsWebFetch returns the web_fetch tool input when this payload is for web_fetch or WebFetch.
func (in Input) AsWebFetch() (WebFetchInput, bool) {
	return common.AsFold[WebFetchInput](in.Input, ToolWebFetch, ToolWebFetchClaude)
}

// AsWebSearch returns the web_search tool input when this payload is for web_search or WebSearch.
func (in Input) AsWebSearch() (WebSearchInput, bool) {
	return common.AsFold[WebSearchInput](in.Input, ToolWebSearch, ToolWebSearchClaude)
}
