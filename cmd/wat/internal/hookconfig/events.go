package hookconfig

import (
	"maps"
	"slices"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Events returns the native event names the hooks target, grouped by agent.
// Each agent's names are sorted and deduplicated. A missing agent has no
// expected events, and nil hooks produce an empty map.
func Events(hooks []common.Hook) map[string][]string {
	targets := make(map[string]map[string]struct{})
	for _, hook := range hooks {
		for _, target := range hook.Targets() {
			if targets[target.Agent] == nil {
				targets[target.Agent] = make(map[string]struct{})
			}
			targets[target.Agent][target.Event] = struct{}{}
		}
	}
	events := make(map[string][]string, len(targets))
	for agent, names := range targets {
		events[agent] = slices.Sorted(maps.Keys(names))
	}
	return events
}
