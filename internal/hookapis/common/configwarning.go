package common

// ConfigWarning is a setting of a hook config file that keeps hooks from
// running.
type ConfigWarning struct {
	// Message names the agent and the setting.
	Message string
	// Fix says how to change the setting.
	Fix string
}
