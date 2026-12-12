package docs

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

type moduleSettings struct {
	Enabled bool            `json:"enabled"`
	Links   settings.Switch `json:"links"`
}

// Register adds the module's check to r, with the settings that cfg holds for
// the module, enabled by default.
func Register(r modules.Registrar, cfg settings.Config) {
	s := moduleSettings{Enabled: true, Links: settings.Switch{Enabled: true}}
	cfg.BindSettings(moduleName, &s)
	r.AddCheck(s.Enabled && s.Links.Enabled, checksapi.New(moduleName, "links", "Relative links in Markdown files point to files of the repository.", checkLinks))
}

const moduleName = "docs"
