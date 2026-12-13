package common

import "slices"

// HookEvents returns the native event names that the hooks target once m adapts
// them, sorted and deduplicated.
func HookEvents(m PortableAdapter, hooks []Hook) []string {
	var events []string
	for _, hook := range hooks {
		native, ok := adapt(m, hook)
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
