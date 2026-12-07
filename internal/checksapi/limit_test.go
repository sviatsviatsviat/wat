package checksapi

import "github.com/sviatsviatsviat/wat/internal/setting"

// limit is the settings of the checks of these tests.
type limit struct{ KiB int64 }

func (l *limit) Bind(b *setting.Binder) { b.Int("kib", &l.KiB, 5, "The limit.") }
