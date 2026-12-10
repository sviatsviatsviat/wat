package docs

import (
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register declares the module’s config template and adds its runtime entries
// when the repository enables the module.
func Register(r *modules.Registry) {
	r.PlainCheck(setting.Template{Name: "docs", Header: "Markdown documentation stays consistent with the repository's files."}, "links", "Relative links in Markdown files point to files of the repository.", checkLinks)
}
