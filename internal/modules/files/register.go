package files

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register adds the module's check, which is enabled by default, to r.
func Register(r *modules.Registry) {
	sizeSummary := fmt.Sprintf("Every regular file git tracks, except the exempt ones, is at most max-kib KiB (default %d).", defaultMaxKiB)
	r.Module(moduleName, true, func(src setting.Source) {
		r.AddCheck(checksapi.New(src, "size", sizeSummary, defaultSizeSettings(), checkSize))
	})
}

// moduleName names the module: its key in .wat.json.
const moduleName = "files"
