package cipins

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register adds the checks and hooks of the module to r, with the settings
// they bind from the module's file, when the repository enables the module,
// and nothing otherwise.
func Register(r *modules.Registry) {
	r.Module("ci-pins", "The actions that CI runs are pinned to exact versions.", func(src setting.Source) {
		r.AddCheck(checksapi.Plain(src, "actions", "Every action a GitHub Actions workflow uses is pinned to an exact @vN.N.N tag.", checkActions))
	})
}
