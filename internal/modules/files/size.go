package files

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"syscall"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// Checks returns the checks of the files module, in the order they run.
func Checks() []checksapi.Check {
	return []checksapi.Check{{
		Name:    "size",
		Summary: fmt.Sprintf("Every regular file git tracks, except the exempt ones, is at most max-kib KiB (default %d).", defaultMaxKiB),
		Run:     checkSize,
		Options: newSizeOptions,
	}}
}

// checkSize reports each regular file git tracks that is larger than the
// max-kib option and not exempt. Symlinks, submodules and tracked files
// deleted from the checkout are not files of the checkout to measure.
func checkSize(ctx context.Context, repo *checksapi.Repo) error {
	opts, ok := repo.Options.(*sizeOptions)
	if !ok {
		return fmt.Errorf("options are %T, want *sizeOptions", repo.Options)
	}
	paths, err := repo.TrackedFiles(ctx)
	if err != nil {
		return err
	}
	for _, p := range paths {
		if opts.exempts(p) {
			continue
		}
		info, err := fs.Lstat(repo.FS, p)
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
			continue
		}
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() && info.Size() > opts.MaxKiB*1024 {
			kib := (info.Size() + 1023) / 1024
			repo.Fail(p, fmt.Sprintf("%d KiB is over the %d KiB limit", kib, opts.MaxKiB))
		}
	}
	return nil
}
