package common

import "fmt"

// SettingsOf returns the settings of the hook's module in env as the module's
// settings type S, which is what Module.Settings creates. It is the one place
// a hook names that type. It fails when the module takes no settings or its
// settings are of another type, so a hook never runs on defaults it did not
// ask for. The caller must not modify the result, which all of the module's
// hooks share.
func SettingsOf[S any](env Env) (*S, error) {
	s, ok := env.Settings().(*S)
	if !ok {
		return nil, fmt.Errorf("settings are %T, want %T", env.Settings(), s)
	}
	return s, nil
}
