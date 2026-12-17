package changelog

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
)

// Register adds the module's check to r, with the settings .wat.json holds for
// the module, enabled by default.
func Register(r *composition.Registry) {
	s, m := r.Module(moduleName, defaultSettings(), (*moduleSettings).Validate)
	formatSummary := "CHANGELOG.md follows Keep a Changelog 1.1.0: [Unreleased] first, then releases newest first, each with an entry."
	m.AddCheck(s.Format.Enabled, "format", formatSummary, func(ctx context.Context, repo *checks.Repo) error {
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
