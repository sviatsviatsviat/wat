package claude

import (
	"encoding/json"
	"slices"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func reconcile(file *hooks.JSONObject, managed func(string) bool) error {
	var byEvent map[string][]matcherGroup
	if err := file.Get(hooksKey, &byEvent); err != nil {
		return err
	}
	if byEvent == nil {
		byEvent = map[string][]matcherGroup{}
	}
	for event, groups := range byEvent {
		groups = withoutManaged(groups, managed)
		if len(groups) == 0 {
			delete(byEvent, event)
			continue
		}
		byEvent[event] = groups
	}
	return file.Set(hooksKey, byEvent)
}

func withoutManaged(groups []matcherGroup, managed func(string) bool) []matcherGroup {
	var out []matcherGroup
	for _, g := range groups {
		g.Hooks = slices.DeleteFunc(g.Hooks, func(raw json.RawMessage) bool {
			var h handler
			if err := json.Unmarshal(raw, &h); err != nil {
				return false
			}
			return (h.Type == "" || h.Type == commandType) && managed(fromRoot(h.Command))
		})
		if len(g.Hooks) > 0 {
			out = append(out, g)
		}
	}
	return out
}
