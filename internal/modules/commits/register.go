package commits

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

type moduleSettings struct {
	settings.Switch
	Message messageSettings `json:"message"`
}

type messageSettings struct {
	Enabled bool     `json:"enabled"`
	Scopes  []string `json:"scopes"`
}

// Register adds the module's check to r, with the settings .wat.json holds for
// the module, enabled by default.
func Register(r *composition.Registry) {
	s, m := r.Module(moduleName, defaultSettings(), nil)
	messageSummary := "The subject of the commit message is a conventional commit with a known type and scope."
	m.AddCommitMessageCheck(s.Message.Enabled, "message", messageSummary, func(_ context.Context, repo *checks.Repo) error {
		checkMessage(repo, s.Message.Scopes)
		return nil
	})
}

const moduleName = "commits"

func defaultSettings() moduleSettings {
	return moduleSettings{Enabled: true, Message: messageSettings{Enabled: true, Scopes: []string{}}}
}

func checkMessage(repo *checks.Repo, scopes []string) {
	subject := subjectOf(repo.CommitMessage)
	m := subjectPattern.FindStringSubmatch(subject)
	if m == nil {
		repo.Fail("", fmt.Sprintf(`subject %q must be "<type>: <subject>" or "<type>(<scope>): <subject>"`, subject))
		return
	}
	commitType, scope, text := m[1], m[2], m[3]
	if err := settings.OneOf(commitType, "feat", "fix", "refactor", "test", "docs", "chore"); err != nil {
		repo.Fail("", fmt.Sprintf("type %v", err))
	}
	if scope != "" && len(scopes) > 0 {
		if err := settings.OneOf(scope, scopes...); err != nil {
			repo.Fail("", fmt.Sprintf("scope %v", err))
		}
	}
	if strings.HasSuffix(text, ".") {
		repo.Fail("", "subject must not end with a period")
	}
}

func subjectOf(message string) string {
	// Git removes blank lines and comments only after the commit-msg hook.
	for line := range strings.Lines(message) {
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "#") {
			return strings.TrimRight(line, " \t\r\n")
		}
	}
	return ""
}

var subjectPattern = regexp.MustCompile(`^(\w+)(?:\(([^)]+)\))?!?: (\S.*)$`)
