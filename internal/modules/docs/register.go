package docs

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register adds the checks and hooks of the module to r, with the settings
// they bind from the module's file, when the repository enables the module,
// and nothing otherwise.
func Register(r *modules.Registry) {
	r.Module("docs", "Markdown documentation stays consistent with the repository's files.", func(src setting.Source) {
		r.AddCheck(checksapi.Plain(src, "links", "Relative links in Markdown files point to files of the repository.", checkLinks))
	})
}
