package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/portable"
)

// Register adds the manifest of Cursor to r, the Registry that the composition root
// resolves the portable hooks of modules with.
func Register(r *common.Registry) {
	r.Add(portable.Manifest())
}
