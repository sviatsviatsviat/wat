package docs

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// moduleSettings are the settings of the module: its object in .wat.json.
type moduleSettings struct {
	// Enabled is whether the module runs its check.
	Enabled bool `json:"enabled"`
	// Links holds the switch of the links check.
	Links settings.Switch `json:"links"`
}

// Register adds the module's check to r, with the settings that cfg holds for
// the module, enabled by default.
func Register(r *modules.Registry, cfg settings.Config) {
	s := moduleSettings{Enabled: true, Links: settings.Switch{Enabled: true}}
	cfg.BindSettings(moduleName, &s)
	r.AddCheck(checksapi.New(moduleName, "links", "Relative links in Markdown files point to files of the repository.", s.Enabled && s.Links.Enabled, checkLinks))
}

// moduleName names the module: its key in .wat.json.
const moduleName = "docs"
