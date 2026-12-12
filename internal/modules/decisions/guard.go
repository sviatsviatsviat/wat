package decisions

import (
	"context"
	"os"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
)

const moduleName = "decisions"

func existsOnBase(ctx context.Context, root, base, rel string) (bool, error) {
	return branch.Git{Root: root}.ExistsOnBase(ctx, base, rel)
}

func onDisk(root, rel string) bool {
	_, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
	return err == nil
}

func noRead(string, string) (string, error) { return "", nil }
