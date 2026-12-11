package config

import (
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookconfig"
	"github.com/sviatsviatsviat/wat/internal/modules"
)

// eventsOf returns the Claude Code events that the hooks of r target.
func eventsOf(r *modules.Registry) []string {
	return hookconfig.Events(r.Hooks())["claude"]
}
