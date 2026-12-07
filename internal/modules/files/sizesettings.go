package files

import (
	"slices"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// defaultMaxKiB is the default of the max-kib setting of the size check.
const defaultMaxKiB = 512

// sizeSettings are the settings of the size check.
type sizeSettings struct {
	// MaxKiB is the largest size, in KiB, of a regular file git tracks. It is
	// at least 1.
	MaxKiB int64
	// Exempt lists globs, as consent.GlobMatch reads them, of tracked files that may be
	// larger. Empty exempts none.
	Exempt []string
}

// Bind declares the keys of the size check's table.
func (s *sizeSettings) Bind(b *setting.Binder) {
	b.Int("max-kib", &s.MaxKiB, defaultMaxKiB, "The largest size of a regular file git tracks, in KiB.", setting.AtLeast(1))
	b.Strings("exempt", &s.Exempt, []string{}, `Globs of tracked files that may be larger, such as "pnpm-lock.yaml" or "testdata/**".`, consent.GlobCheck)
}

// exempts reports whether the slash-separated path name, relative to the
// repository root, matches one of the exempt globs.
func (s *sizeSettings) exempts(name string) bool {
	return slices.ContainsFunc(s.Exempt, func(p string) bool { return consent.GlobMatch(p, name) })
}
