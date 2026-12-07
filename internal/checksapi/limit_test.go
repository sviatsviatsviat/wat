package checksapi

import "github.com/sviatsviatsviat/wat/internal/setting"

// kibKey is the key of limit.
const kibKey = "kib"

// limit is the settings of the checks of these tests.
type limit struct{ KiB int64 }

func (l *limit) Bind(b *setting.Binder) { b.Int(kibKey, &l.KiB, 5, "The limit.") }
