package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/agents/common"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
)

const dialect = "cursor"

// Register adds Cursor to r, the Registry that the composition root takes every
// agent from.
func Register(r *composition.Registry) {
	// Cursor runs project hooks from the project root:
	// https://cursor.com/docs/hooks
	config := common.FlatHookConfig{File: ".cursor/hooks.json"}.HookConfig()
	r.Register(dialect, config, nil)
}
