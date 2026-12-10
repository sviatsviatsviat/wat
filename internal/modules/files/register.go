package files

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register adds the checks and hooks of the module to r, with the settings
// they bind from the module's file, when the repository enables the module,
// and nothing otherwise.
func Register(r *modules.Registry) {
	r.Module(moduleName, "The files git tracks stay small.", func(src setting.Source) {
		r.AddCheck(checksapi.New(src, "size", fmt.Sprintf("Every regular file git tracks, except the exempt ones, is at most max-kib KiB (default %d).", defaultMaxKiB), checkSize))
	})
}

// moduleName names the module: the stem of its file in .wat/.
const moduleName = "files"
