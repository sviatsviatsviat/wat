package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func newWorkTree(root string) func(ctx context.Context, dir string) (string, error) {
	return func(ctx context.Context, dir string) (string, error) {
		dir = existing(dir)
		cdup, common, found, err := inspect(ctx, dir)
		if err != nil || !found {
			return "", err
		}
		_, rootCommon, found, err := inspect(ctx, root)
		if err != nil || !found || common != rootCommon {
			// Rules guard this repository, and a hook still sees where the agent is
			// through the event's cwd.
			return "", err
		}
		// Not --show-toplevel: git canonicalizes its path (symlinks, Windows short
		// names), but a hook compares it with the paths of the agent's own spelling.
		return filepath.Join(dir, filepath.FromSlash(cdup)), nil
	}
}

func inspect(ctx context.Context, dir string) (cdup, common string, found bool, err error) {
	// The git directory that all work trees of a repository share tells whether
	// two directories belong to one.
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--show-cdup", "--path-format=absolute", "--git-common-dir")
	cmd.Dir = dir
	// The message below is matched, so git must not localize it.
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		// A directory in no work tree is no failure; any other git failure is.
		if errors.As(err, &exit) && strings.Contains(stderr.String(), "not a git repository") {
			return "", "", false, nil
		}
		return "", "", false, fmt.Errorf("git rev-parse in %s: %w: %s", dir, err, strings.TrimSpace(stderr.String()))
	}
	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(lines) == 1 {
		// Inside a .git directory git prints the common directory only: there is no work tree.
		return "", "", false, nil
	}
	if len(lines) != 2 {
		return "", "", false, fmt.Errorf("git rev-parse in %s: unexpected output %q", dir, out)
	}
	return lines[0], lines[1], true, nil
}

func existing(dir string) string {
	// A file an agent creates may sit in a directory that does not exist yet.
	for {
		if _, err := os.Stat(dir); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return dir
		}
		dir = parent
	}
}
