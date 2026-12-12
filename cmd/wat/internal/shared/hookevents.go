package shared

import (
	"maps"
	"slices"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// HookEvents returns the native event names the hooks target, by agent, sorted and
// deduplicated. Nil hooks give an empty map.
func HookEvents(hooks []common.Hook) map[string][]string {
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
