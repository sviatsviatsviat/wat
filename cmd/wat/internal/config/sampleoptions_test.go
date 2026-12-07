package config

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// sampleOptions are the settings of the size check of testModules.
type sampleOptions struct {
	Limit int64
	Names []string
	Plain string
}

func (o *sampleOptions) Bind(b *setting.Binder) {
	b.Int("limit", &o.Limit, 10, "The limit,\nin KiB.", func(v int64) error {
		if v < 0 {
			return errors.New("must not be negative")
		}
		return nil
	})
	b.Strings("names", &o.Names, []string{}, "Names to skip.")
	b.String("plain", &o.Plain, "p", "")
}
