package docs

import (
	"github.com/sviatsviatsviat/wat/internal/core/settings"
	"github.com/sviatsviatsviat/wat/internal/modules"
)

type moduleSettings struct {
	settings.Switch
	Links settings.Switch `json:"links"`
}

// Register adds the module's check to r, with the settings .wat.json holds for
// the module, enabled by default.
func Register(r *modules.Registry) {
	s, m := r.Module(moduleName, moduleSettings{Enabled: true, Links: settings.Switch{Enabled: true}}, nil)
	m.AddCheck(s.Links.Enabled, "links", "Relative links in Markdown files point to files of the repository.", checkLinks)
}

const moduleName = "docs"
