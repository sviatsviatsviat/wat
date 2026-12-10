package modules

import "github.com/sviatsviatsviat/wat/internal/setting"

// kibLimit are the settings of a check or of the hooks in the tests.
type kibLimit struct{ KiB int64 }

func (l *kibLimit) Bind(b *setting.Binder) { b.Int("kib", &l.KiB, 5, "") }
