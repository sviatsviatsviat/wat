package decisions

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/core/branch"
	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/rules"
)

// Register adds the module's checks to r, with the settings .wat.json holds for
// the module, enabled by default.
func Register(r *composition.Registry) {
	s, m := r.Module("decisions", defaultSettings(), (*moduleSettings).Validate)
	// MADR 4.0.0 is at https://adr.github.io/madr/; the pros and cons come from
	// its full template.
	recordsSummary := "Decision records are numbered files in dir (default " + defaultDir + ") that follow the MADR minimal template with pros and cons and name no source code."
	m.AddCheck(s.Records.Enabled, "records", recordsSummary, func(ctx context.Context, repo *checks.Repo) error {
		return checkRecords(ctx, repo, s.Records)
	})
	m.AddBranchCheck(s.Accepted.Enabled, "accepted", "The branch changes and deletes no decision record that the base holds.", func(repo *checks.Repo, changes []branch.Change) error {
		warnAccepted(repo, changes, s.Accepted)
		return nil
	})
}

func warnAccepted(repo *checks.Repo, changes []branch.Change, s acceptedSettings) {
	for _, c := range changes {
		if !c.OldExists || !s.isRecord(c.Path) {
			continue
		}
		text := "the branch changed an accepted decision record, which may alter a decision without a new one"
		if !c.NewExists {
			text = "the branch deleted an accepted decision record, which may drop a decision that still holds"
		}
		repo.Warn(c.Path, 0, rules.Cited(text, s.Cite))
	}
}

const defaultDir = "docs/decisions"
