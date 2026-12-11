package changelog

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// Register adds the module's check to r, with the settings that cfg holds for
// the module, enabled by default.
func Register(r *modules.Registry, cfg settings.Config) {
	s := defaultSettings()
	cfg.BindSettings(moduleName, &s)
	formatSummary := "CHANGELOG.md follows Keep a Changelog 1.1.0: [Unreleased] first, then releases newest first, each with an entry."
	r.AddCheck(checksapi.New(moduleName, "format", formatSummary, s.Enabled && s.Format.Enabled, func(ctx context.Context, repo *checksapi.Repo) error {
		return checkFormat(ctx, repo, s.Format)
	}))
}

// moduleName names the module: its key in .wat.json.
const moduleName = "changelog"

// defaultSettings returns the settings of a repository that configures
// nothing: the module and its check are enabled.
func defaultSettings() moduleSettings {
	return moduleSettings{Enabled: true, Format: defaultFormatSettings()}
}

// defaultFormatSettings returns the settings of a repository that configures
// nothing: the check is enabled, for the format only, with no "v" before the
// version.
func defaultFormatSettings() formatSettings {
	return formatSettings{Enabled: true, VersionSource: sourceNone}
}
