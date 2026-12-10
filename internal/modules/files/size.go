package files

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"syscall"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// checks returns the checks of the files module, in the order they run, with
// their settings bound from src.
func checks(src setting.Source) []checksapi.Check {
	return []checksapi.Check{
		checksapi.New(src, "size", fmt.Sprintf("Every regular file git tracks, except the exempt ones, is at most max-kib KiB (default %d).", defaultMaxKiB), checkSize),
	}
}

// checkSize reports each regular file git tracks that is larger than the
// max-kib setting and not exempt. Symlinks, submodules and tracked files
// deleted from the checkout are not files of the checkout to measure.
func checkSize(ctx context.Context, repo *checksapi.Repo, s *sizeSettings) error {
	paths, err := repo.TrackedFiles(ctx)
	if err != nil {
		return err
	}
	for _, p := range paths {
		if s.exempts(p) {
			continue
		}
		info, err := fs.Lstat(repo.FS, p)
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
			continue
		}
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() && info.Size() > s.MaxKiB*1024 {
			kib := (info.Size() + 1023) / 1024
			repo.Fail(p, fmt.Sprintf("%d KiB is over the %d KiB limit", kib, s.MaxKiB))
		}
	}
	return nil
}
