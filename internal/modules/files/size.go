package files

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"syscall"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// maxKiB is the largest size, in KiB, of a file git tracks.
const maxKiB = 512

// Checks returns the checks of the files module, in the order they run.
func Checks() []checksapi.Check {
	return []checksapi.Check{{
		Name:    "size",
		Summary: fmt.Sprintf("Every regular file git tracks is at most %d KiB.", maxKiB),
		Run:     checkSize,
	}}
}

// checkSize reports each regular file git tracks that is larger than maxKiB.
// Symlinks, submodules and tracked files deleted from the checkout are not
// files of the checkout to measure.
func checkSize(ctx context.Context, repo *checksapi.Repo) error {
	paths, err := repo.TrackedFiles(ctx)
	if err != nil {
		return err
	}
	for _, p := range paths {
		info, err := fs.Lstat(repo.FS, p)
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
			continue
		}
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() && info.Size() > maxKiB*1024 {
			kib := (info.Size() + 1023) / 1024
			repo.Fail(p, fmt.Sprintf("%d KiB is over the %d KiB limit", kib, maxKiB))
		}
	}
	return nil
}
