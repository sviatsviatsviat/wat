package consent

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const stateSubdir = "wat"

func reportedFile(record string) string {
	return filepath.Join(stateSubdir, record+"-reported")
}

// ReadReported returns the keys that WriteReported recorded under record in the
// state directory of repo; none yet is an empty set. A module may keep several
// records.
func ReadReported(ctx context.Context, repo Repo, record string) (map[string]bool, error) {
	state, err := openState(ctx, repo)
	if err != nil {
		return nil, err
	}
	defer func() { _ = state.Close() }()
	data, err := state.ReadFile(reportedFile(record))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	reported := make(map[string]bool)
	for line := range strings.SplitSeq(string(data), "\n") {
		if line != "" {
			reported[line] = true
		}
	}
	return reported, nil
}

// WriteReported replaces the keys recorded under record with keys, one per
// line, so a key must hold no newline.
func WriteReported(ctx context.Context, repo Repo, record string, keys []string) error {
	state, err := openState(ctx, repo)
	if err != nil {
		return err
	}
	defer func() { _ = state.Close() }()
	if err := state.MkdirAll(stateSubdir, 0o750); err != nil {
		return err
	}
	return state.WriteFile(reportedFile(record), []byte(strings.Join(keys, "\n")+"\n"), 0o600)
}

func openState(ctx context.Context, repo Repo) (*os.Root, error) {
	dir, err := repo.StateDir(ctx)
	if err != nil {
		return nil, err
	}
	return os.OpenRoot(dir)
}
