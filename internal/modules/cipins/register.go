package cipins

import (
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register declares the module’s config template and adds its runtime entries
// when the repository enables the module.
func Register(r *modules.Registry) {
	r.PlainCheck(setting.Template{Name: "ci-pins", Header: "The actions that CI runs are pinned to exact versions."}, "actions", "Every action a GitHub Actions workflow uses is pinned to an exact @vN.N.N tag.", checkActions)
}
