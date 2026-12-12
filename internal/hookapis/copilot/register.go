package copilot

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/portable"
)

// Register adds the manifest of GitHub Copilot to r, the Registry that the composition root
// resolves the portable hooks of modules with.
func Register(r *common.Registry) {
	r.Add(portable.Manifest())
}
