package hooks

import "slices"

// TargetEvents returns the events that hs target, sorted and without repeats.
func TargetEvents(hs []Hook) []string {
	var events []string
	for _, hook := range hs {
		events = append(events, hook.Target.Event)
	}
	slices.Sort(events)
	return slices.Compact(events)
}
