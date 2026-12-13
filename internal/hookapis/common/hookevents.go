package common

import "slices"

func hookEvents(hooks []Hook) []string {
	var events []string
	for _, hook := range hooks {
		events = append(events, hook.Target.Event)
	}
	slices.Sort(events)
	return slices.Compact(events)
}
