package claude

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/portable"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Register adds the manifest of Claude Code to r, the Registry that the composition root
// resolves the portable hooks of modules with.
func Register(r *common.Registry) {
	r.Add(portable.Manifest())
}
