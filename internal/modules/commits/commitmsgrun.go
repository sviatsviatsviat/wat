package commits

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/agents/git"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

func commitMsgRun(s *hookSettings) func(context.Context, hooks.Env, git.CommitMsgEvent) (*git.CommitMsgOutput, error) {
	return func(_ context.Context, _ hooks.Env, e git.CommitMsgEvent) (*git.CommitMsgOutput, error) {
		problems := subjectProblems(subjectOf(e.Message), s.Scopes)
		if len(problems) == 0 {
			return nil, nil
		}
		return git.CommitMsg.Output(fmt.Sprintf("commit message: %s", strings.Join(problems, "\ncommit message: "))), nil
	}
}

func subjectOf(message string) string {
	for line := range strings.Lines(message) {
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "#") {
			return strings.TrimRight(line, " \t\r\n")
		}
	}
	return ""
}

func subjectProblems(subject string, scopes []string) []string {
	m := subjectPattern.FindStringSubmatch(subject)
	if m == nil {
		return []string{fmt.Sprintf(`subject %q must be "<type>: <subject>" or "<type>(<scope>): <subject>"`, subject)}
	}
	commitType, scope, text := m[1], m[2], m[3]
	var problems []string
	if err := settings.OneOf(commitType, "feat", "fix", "refactor", "test", "docs", "chore"); err != nil {
		problems = append(problems, fmt.Sprintf("type %v", err))
	}
	if scope != "" && len(scopes) > 0 {
		if err := settings.OneOf(scope, scopes...); err != nil {
			problems = append(problems, fmt.Sprintf("scope %v", err))
		}
	}
	if strings.HasSuffix(text, ".") {
		problems = append(problems, "subject must not end with a period")
	}
	return problems
}

var subjectPattern = regexp.MustCompile(`^(\w+)(?:\(([^)]+)\))?!?: (\S.*)$`)
