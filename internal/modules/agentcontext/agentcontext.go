package agentcontext

import (
	"context"
	"errors"
	"io/fs"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

const (
	claudeMD     = "CLAUDE.md"
	agentsImport = "@AGENTS.md"
)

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
