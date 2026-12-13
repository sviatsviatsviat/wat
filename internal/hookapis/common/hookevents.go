package common

import "slices"

// HookEvents returns the native event names that the hooks target once m adopts
// them, sorted and deduplicated.
func HookEvents(m Manifest, hooks []Hook) []string {
	var events []string
	for _, hook := range hooks {
		native, ok := adopt(m, hook)
		if !ok {
			continue
		}
		for _, target := range native.Targets() {
			events = append(events, target.Event)
		}
	}
	slices.Sort(events)
	return slices.Compact(events)
}
