package consent

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
)

// Repo is the git access a Scan needs. Git returns the implementation that
// runs git.
type Repo interface {
	// Changes returns the files the branch changed since it left base, as
	// branch.Git.Changes does, including its error for a base that names no
	// commit.
	Changes(ctx context.Context, base string) ([]branch.Change, error)
	// StateDir returns the absolute path of the directory, private to the
	// working tree, where the scan keeps what it reported.
	StateDir(ctx context.Context) (string, error)
}
