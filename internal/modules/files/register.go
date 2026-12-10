package files

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register declares the module’s config template and adds its runtime entries
// when the repository enables the module.
func Register(r *modules.Registry) {
	sizeSummary := fmt.Sprintf("Every regular file git tracks, except the exempt ones, is at most max-kib KiB (default %d).", defaultMaxKiB)
	file := setting.Template{Name: moduleName, Header: "The files git tracks stay small."}
	file.Check("size", sizeSummary, &sizeSettings{})
	r.Module(file, func(src setting.Source) {
		r.AddCheck(checksapi.New(src, "size", sizeSummary, checkSize))
	})
}

// moduleName names the module: the stem of its file in .wat/.
const moduleName = "files"
