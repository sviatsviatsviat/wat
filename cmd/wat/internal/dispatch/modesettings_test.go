package dispatch

import "github.com/sviatsviatsviat/wat/internal/setting"

// modeSettings are the hook settings of a module in the tests.
type modeSettings struct{ Mode string }

func (s *modeSettings) Bind(b *setting.Binder) { b.String("mode", &s.Mode, "", "") }
