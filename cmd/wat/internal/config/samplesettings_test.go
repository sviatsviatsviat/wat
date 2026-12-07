package config

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// sampleSettings are the hook settings of the gh module of settingsModules.
type sampleSettings struct {
	Mode  string
	Paths []string
	Rules []sampleRule
}

func (s *sampleSettings) Bind(b *setting.Binder) {
	b.String("mode", &s.Mode, "lax", "How strict\nto be.", func(v string) error {
		if v == bogusMode {
			return errors.New("must not be bogus")
		}
		return nil
	})
	b.Strings("paths", &s.Paths, []string{}, "Paths to skip.")
	setting.Tables(b, rulesKey, &s.Rules, []sampleRule{}, "", bindSampleRule)
}
