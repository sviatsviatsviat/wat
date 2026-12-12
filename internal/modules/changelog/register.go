package changelog

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
)

// Register adds the module's check to r, with the settings .wat.json holds for
// the module, enabled by default.
func Register(r modules.Registrar) {
	s, m := modules.Open(r, moduleName, defaultSettings())
	formatSummary := "CHANGELOG.md follows Keep a Changelog 1.1.0: [Unreleased] first, then releases newest first, each with an entry."
	m.AddCheck(s.Format.Enabled, "format", formatSummary, func(ctx context.Context, repo *checksapi.Repo) error {
		return checkFormat(ctx, repo, s.Format)
	})
}

const moduleName = "changelog"

func defaultSettings() moduleSettings {
	return moduleSettings{Enabled: true, Format: defaultFormatSettings()}
}

func defaultFormatSettings() formatSettings {
	return formatSettings{Enabled: true, VersionSource: sourceNone}
}
