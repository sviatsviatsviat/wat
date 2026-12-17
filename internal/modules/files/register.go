package files

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"syscall"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
)

// Register adds the module's check to r, with the settings .wat.json holds for
// the module, enabled by default.
func Register(r *composition.Registry) {
	s, m := r.Module(moduleName, defaultSettings(), (*moduleSettings).Validate)
	sizeSummary := fmt.Sprintf("Every regular file git tracks, except the exempt ones, is at most maxKib KiB (default %d).", defaultMaxKiB)
	m.AddCheck(s.Size.Enabled, "size", sizeSummary, func(ctx context.Context, repo *checks.Repo) error {
		return checkSize(ctx, repo, s.Size)
	})
}

const moduleName = "files"

func defaultSettings() moduleSettings {
	return moduleSettings{Enabled: true, Size: defaultSizeSettings()}
}

func defaultSizeSettings() sizeSettings {
	return sizeSettings{Enabled: true, MaxKiB: defaultMaxKiB, Exempt: []string{}}
}

func checkSize(ctx context.Context, repo *checks.Repo, s sizeSettings) error {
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

const defaultMaxKiB = 512
