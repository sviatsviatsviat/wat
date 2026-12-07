package modules

import "github.com/sviatsviatsviat/wat/internal/setting"

// noKeys are the settings of a check that has no key.
type noKeys struct{}

func (*noKeys) Bind(*setting.Binder) {}
