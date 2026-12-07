package config

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// bogusDefaults has a default that its own check rejects.
type bogusDefaults struct{ Mode string }

func (s *bogusDefaults) Bind(b *setting.Binder) {
	b.String("mode", &s.Mode, bogusMode, "", func(v string) error {
		if v == bogusMode {
			return errors.New("must not be bogus")
		}
		return nil
	})
}
