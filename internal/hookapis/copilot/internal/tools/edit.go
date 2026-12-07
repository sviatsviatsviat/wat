package tools

import (
	"strings"
)

// Canonical edit tool names accepted by [Input.AsEdit].
const (
	ToolEdit             = "edit"
	ToolEditClaude       = "Edit"
	ToolStrReplaceEditor = "str_replace_editor"
	ToolApplyPatch       = "apply_patch"
)

// EditInput is the input schema for the edit tool.
type EditInput struct {
	Path      string `json:"path"`
	Content   string `json:"content,omitempty"`
	OldString string `json:"old_string,omitempty"`
	NewString string `json:"new_string,omitempty"`
	Patch     string `json:"patch,omitempty"`
}

func toolNameFold(got string, want ...string) bool {
	for _, name := range want {
		if strings.EqualFold(got, name) {
			return true
		}
	}
	return false
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
