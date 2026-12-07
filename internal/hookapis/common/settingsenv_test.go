package common

type settingsEnv struct{ value any }

func (settingsEnv) Root() string { return "/r" }

func (e settingsEnv) Settings() any { return e.value }
