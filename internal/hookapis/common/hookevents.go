package common

import "slices"

func hookEvents(adapter PortableAdapter, hooks []Hook) []string {
	var events []string
	for _, hook := range hooks {
		native, ok := adapter(hook)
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
