package files

import (
	"errors"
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
	MaxKiB int64 `json:"max-kib"`
	// Exempt lists globs, as consent.GlobMatch reads them, of tracked files that may be
	// larger. Empty exempts none.
	Exempt []string `json:"exempt"`
}

// defaultSizeSettings returns the settings of a repository that configures
// nothing: the default limit and no exemption.
func defaultSizeSettings() sizeSettings {
	return sizeSettings{MaxKiB: defaultMaxKiB, Exempt: []string{}}
}

// Validate rejects a limit below 1 KiB and a bad glob.
func (s sizeSettings) Validate() error {
	return errors.Join(
		setting.Field("max-kib", setting.AtLeast(s.MaxKiB, 1)),
		setting.Field("exempt", setting.Each(s.Exempt, consent.GlobCheck)),
	)
}

// exempts reports whether the slash-separated path name, relative to the
// repository root, matches one of the exempt globs.
func (s sizeSettings) exempts(name string) bool {
	return slices.ContainsFunc(s.Exempt, func(p string) bool { return consent.GlobMatch(p, name) })
}
