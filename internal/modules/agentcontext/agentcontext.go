package agentcontext

import (
	"context"
	"errors"
	"io/fs"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

const (
	claudeMD     = "CLAUDE.md"
	agentsImport = "@AGENTS.md"
)

// checks returns the checks of the agent-context module, in the order they run. They take no settings.
func checks(setting.Source) []checksapi.Check {
	return []checksapi.Check{
		checksapi.Plain("agents-import", "CLAUDE.md at the repository root has a line that is exactly "+agentsImport+".", checkAgentsImport),
		checksapi.Plain("skills", "The skills in .agents/skills have a matching name and a description, and .claude/skills links to them.", checkSkills),
	}
}

// checkAgentsImport reports a CLAUDE.md that is missing or has no line equal
// to "@AGENTS.md" once the file is trimmed. Lines are split at "\n" only, so a
// line that ends in "\r" does not match.
func checkAgentsImport(_ context.Context, repo *checksapi.Repo) error {
	data, err := fs.ReadFile(repo.FS, claudeMD)
	if errors.Is(err, fs.ErrNotExist) {
		repo.Fail(claudeMD, "is missing")
		return nil
	}
	if err != nil {
		return err
	}
	for line := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
		if line == agentsImport {
			return nil
		}
	}
	repo.Fail(claudeMD, "must import "+agentsImport)
	return nil
}
