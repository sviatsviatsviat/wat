package files

import (
	"errors"
	"fmt"
	"slices"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// defaultMaxKiB is the default of the max-kib option of the size check.
const defaultMaxKiB = 512

// sizeOptions are the options of the size check.
type sizeOptions struct {
	// MaxKiB is the largest size, in KiB, of a regular file git tracks. It is
	// at least 1.
	MaxKiB int64 `toml:"max-kib" doc:"The largest size of a regular file git tracks, in KiB."`
	// Exempt lists globs, as consent.GlobMatch reads them, of tracked files that may be
	// larger. Empty exempts none.
	Exempt []string `toml:"exempt" doc:"Globs of tracked files that may be larger, such as \"pnpm-lock.yaml\" or \"testdata/**\"."`
}

// newSizeOptions returns the options of the size check at their defaults.
func newSizeOptions() any {
	return &sizeOptions{MaxKiB: defaultMaxKiB, Exempt: []string{}}
}

// Validate reports an option that the size check cannot use: a limit below
// 1 KiB or an exempt glob that consent.GlobValid rejects.
func (o *sizeOptions) Validate() error {
	var errs []error
	if o.MaxKiB < 1 {
		errs = append(errs, errors.New("max-kib must be at least 1"))
	}
	for _, p := range o.Exempt {
		if !consent.GlobValid(p) {
			errs = append(errs, fmt.Errorf("exempt: bad pattern %q", p))
		}
	}
	return errors.Join(errs...)
}

// exempts reports whether the slash-separated path name, relative to the
// repository root, matches one of the exempt globs.
func (o *sizeOptions) exempts(name string) bool {
	return slices.ContainsFunc(o.Exempt, func(p string) bool { return consent.GlobMatch(p, name) })
}
