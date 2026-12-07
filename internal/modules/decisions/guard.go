package decisions

import (
	"context"
	"os"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
)

// moduleName names the module, and so the state file of its Stop scan.
const moduleName = "decisions"

// existsOnBase is the existsFunc that asks git.
func existsOnBase(ctx context.Context, root, base, rel string) (bool, error) {
	return branch.Git{Root: root}.ExistsOnBase(ctx, base, rel)
}

// onDisk is the onDiskFunc that reads the file system.
func onDisk(root, rel string) bool {
	_, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
	return err == nil
}

// noRead stands in for a consent.ReadFunc: the guard judges the path of a
// call, never its text, so it reads no file.
func noRead(string, string) (string, error) { return "", nil }
