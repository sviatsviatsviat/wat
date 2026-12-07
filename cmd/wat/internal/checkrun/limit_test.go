package checkrun

import "github.com/sviatsviatsviat/wat/internal/setting"

// limit is the settings of the check that TestRun_passesSettingsToChecks runs.
type limit struct{ KiB int64 }

func (l *limit) Bind(b *setting.Binder) { b.Int("kib", &l.KiB, 5, "") }
