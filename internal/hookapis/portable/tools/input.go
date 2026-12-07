package tools

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Input is the tool input payload on a normalized ToolCall.
type Input struct {
	name   string
	native string
	raw    json.RawMessage
}

// NewInput returns an Input bound to canonical and native tool names.
// It panics if both names and raw are empty.
func NewInput(canonical, native string, raw json.RawMessage) Input {
	if canonical == "" && native == "" && len(raw) == 0 {
		panic("tools: NewInput called with empty tool names and empty payload")
	}
	return Input{
		name:   canonical,
		native: native,
		raw:    common.CloneBytes(raw),
	}
}

// Name returns the canonical tool name (bash, write, read, …).
func (in Input) Name() string { return in.name }

// Native returns the original agent tool name.
func (in Input) Native() string { return in.native }

// Raw returns a copy of the native tool input JSON.
func (in Input) Raw() json.RawMessage { return common.CloneBytes(in.raw) }

// HasRaw reports whether this input carries a JSON payload.
func (in Input) HasRaw() bool { return len(in.raw) > 0 }

func as[T any](in Input, expected string) (T, bool) {
	var v T
	if in.name != expected {
		return v, false
	}
	if len(in.raw) == 0 {
		return v, true
	}
	if json.Unmarshal(in.raw, &v) == nil {
		return v, true
	}
	var zero T
	return zero, false
}

// AsBash returns the bash tool input when this payload is for a shell tool.
func (in Input) AsBash() (BashInput, bool) {
	return as[BashInput](in, ToolBash)
}

// AsEdit returns the edit tool input when this payload is for an edit tool.
func (in Input) AsEdit() (EditInput, bool) {
	if in.name != ToolEdit {
		return EditInput{}, false
	}
	var wire struct {
		Path      string `json:"path"`
		FilePath  string `json:"file_path"`
		Content   string `json:"content"`
		OldString string `json:"old_string"`
		NewString string `json:"new_string"`
	}
	if len(in.raw) == 0 {
		return EditInput{}, true
	}
	if json.Unmarshal(in.raw, &wire) == nil {
		path := wire.Path
		if path == "" {
			path = wire.FilePath
		}
		return EditInput{
			Path:      path,
			Content:   wire.Content,
			OldString: wire.OldString,
			NewString: wire.NewString,
		}, true
	}
	return EditInput{}, false
}

// AsGlob returns the glob tool input when this payload is for a glob tool.
func (in Input) AsGlob() (GlobInput, bool) {
	return as[GlobInput](in, ToolGlob)
}

// AsGrep returns the grep tool input when this payload is for a grep tool.
func (in Input) AsGrep() (GrepInput, bool) {
	return as[GrepInput](in, ToolGrep)
}

// AsRead returns the read tool input when this payload is for a read tool.
func (in Input) AsRead() (ReadInput, bool) {
	if in.name != ToolRead {
		return ReadInput{}, false
	}
	var wire struct {
		Path     string `json:"path"`
		FilePath string `json:"file_path"`
		Offset   int    `json:"offset"`
		Limit    int    `json:"limit"`
	}
	if len(in.raw) == 0 {
		return ReadInput{}, true
	}
	if json.Unmarshal(in.raw, &wire) == nil {
		path := wire.Path
		if path == "" {
			path = wire.FilePath
		}
		return ReadInput{Path: path, Offset: wire.Offset, Limit: wire.Limit}, true
	}
	return ReadInput{}, false
}

// AsTask returns the task tool input when this payload is for a task/agent tool.
func (in Input) AsTask() (TaskInput, bool) {
	return as[TaskInput](in, ToolTask)
}

// AsWebFetch returns the web_fetch tool input when this payload is for web_fetch.
func (in Input) AsWebFetch() (WebFetchInput, bool) {
	return as[WebFetchInput](in, ToolWebFetch)
}

// AsWebSearch returns the web_search tool input when this payload is for web_search.
func (in Input) AsWebSearch() (WebSearchInput, bool) {
	return as[WebSearchInput](in, ToolWebSearch)
}

// AsWrite returns the write tool input when this payload is for a write tool.
func (in Input) AsWrite() (WriteInput, bool) {
	if in.name != ToolWrite {
		return WriteInput{}, false
	}
	var wire struct {
		Path     string `json:"path"`
		FilePath string `json:"file_path"`
		Content  string `json:"content"`
	}
	if len(in.raw) == 0 {
		return WriteInput{}, true
	}
	if json.Unmarshal(in.raw, &wire) == nil {
		path := wire.Path
		if path == "" {
			path = wire.FilePath
		}
		return WriteInput{Path: path, Content: wire.Content}, true
	}
	return WriteInput{}, false
}

// ToolGlob is the normalized name for glob search tools.
const ToolGlob = common.ToolGlob

// ToolGrep is the normalized name for grep search tools.
const ToolGrep = common.ToolGrep

// ToolTask is the normalized name for subagent or task tools.
const ToolTask = common.ToolTask

// ToolWebFetch is the normalized name for web fetch tools.
const ToolWebFetch = common.ToolWebFetch

// ToolWebSearch is the normalized name for web search tools.
const ToolWebSearch = common.ToolWebSearch
