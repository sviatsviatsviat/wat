package files

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"syscall"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// Register adds the module's check to r, with the settings that cfg holds for
// the module, enabled by default.
func Register(r *modules.Registry, cfg settings.Config) {
	s := defaultSettings()
	cfg.BindSettings(moduleName, &s)
	sizeSummary := fmt.Sprintf("Every regular file git tracks, except the exempt ones, is at most max-kib KiB (default %d).", defaultMaxKiB)
	r.AddCheck(checksapi.New(moduleName, "size", sizeSummary, s.Enabled && s.Size.Enabled, func(ctx context.Context, repo *checksapi.Repo) error {
		return checkSize(ctx, repo, s.Size)
	}))
}

// moduleName names the module: its key in .wat.json.
const moduleName = "files"

// defaultSettings returns the settings of a repository that configures
// nothing: the module and its check are enabled.
func defaultSettings() moduleSettings {
	return moduleSettings{Enabled: true, Size: defaultSizeSettings()}
}

// defaultSizeSettings returns the settings of a repository that configures
// nothing: the check is enabled, with the default limit and no exemption.
func defaultSizeSettings() sizeSettings {
	return sizeSettings{Enabled: true, MaxKiB: defaultMaxKiB, Exempt: []string{}}
}

// checkSize reports each regular file git tracks that is larger than the
// max-kib setting and not exempt. Symlinks, submodules and tracked files
// deleted from the checkout are not files of the checkout to measure.
func checkSize(ctx context.Context, repo *checksapi.Repo, s sizeSettings) error {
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

// defaultMaxKiB is the default of the max-kib setting of the size check.
const defaultMaxKiB = 512
