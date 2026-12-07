package tools

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// Input is the tool input payload on a Cursor hook event.
type Input struct {
	common.Input
}

// AsEdit returns the edit tool input when this payload is for Write (edit).
func (in Input) AsEdit() (EditInput, bool) {
	return common.As[EditInput](in.Input, ToolWrite)
}

// AsRead returns the Read tool input when this payload is for Read.
func (in Input) AsRead() (ReadInput, bool) {
	return common.As[ReadInput](in.Input, ToolRead)
}

// AsShell returns the Shell tool input when this payload is for Shell.
func (in Input) AsShell() (ShellInput, bool) {
	return common.AsFold[ShellInput](in.Input, ToolShell)
}
