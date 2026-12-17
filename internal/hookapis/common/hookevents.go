package common

import (
	"slices"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func hookEvents(hs []hooks.Hook) []string {
	var events []string
	for _, hook := range hs {
		events = append(events, hook.Target.Event)
	}
	slices.Sort(events)
	return slices.Compact(events)
}
