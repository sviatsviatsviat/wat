package files

import (
	"errors"
	"slices"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

type sizeSettings struct {
	Enabled bool     `json:"enabled"`
	MaxKiB  int64    `json:"max-kib"`
	Exempt  []string `json:"exempt"`
}

func (s sizeSettings) Validate() error {
	return errors.Join(
		settings.Field("max-kib", settings.AtLeast(s.MaxKiB, 1)),
		settings.Field("exempt", settings.Each(s.Exempt, consent.GlobCheck)),
	)
}

func (s sizeSettings) exempts(name string) bool {
	return slices.ContainsFunc(s.Exempt, func(p string) bool { return consent.GlobMatch(p, name) })
}
