package changelog

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Register adds the module's check, which is enabled by default, to r.
func Register(r *modules.Registry) {
	formatSummary := "CHANGELOG.md follows Keep a Changelog 1.1.0: [Unreleased] first, then releases newest first, each with an entry."
	r.Module(moduleName, true, func(src setting.Source) {
		r.AddCheck(checksapi.New(src, "format", formatSummary, defaultFormatSettings(), checkFormat))
	})
}

// moduleName names the module: its key in .wat.json.
const moduleName = "changelog"
