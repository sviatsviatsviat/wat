package claude

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func reconcile(file *common.JSONObject, managed func(string) bool, commands map[string]string) error {
	var hooks map[string][]matcherGroup
	if err := file.Get(hooksKey, &hooks); err != nil {
		return err
	}
	if hooks == nil {
		hooks = map[string][]matcherGroup{}
	}
	for event, groups := range hooks {
		groups = withoutManaged(groups, managed)
		if len(groups) == 0 {
			delete(hooks, event)
			continue
		}
		hooks[event] = groups
	}
	for event, command := range commands {
		// Claude Code runs a hook in the session's current directory, which follows
		// cd: https://code.claude.com/docs/en/hooks
		// json.Marshal would write the "&&" of rootPrefix as "\u0026\u0026".
		var added common.JSONObject
		if err := errors.Join(added.Set("type", commandType), added.Set("command", fmt.Sprintf("%s%s", rootPrefix, command))); err != nil {
			return err
		}
		raw, err := added.MarshalJSON()
		if err != nil {
			return err
		}
		hooks[event] = withHandler(hooks[event], raw)
	}
	return file.Set(hooksKey, hooks)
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

func withHandler(groups []matcherGroup, raw json.RawMessage) []matcherGroup {
	i := slices.IndexFunc(groups, func(g matcherGroup) bool { return g.Matcher == "" && len(g.If) == 0 })
	if i < 0 {
		return append(groups, matcherGroup{Hooks: []json.RawMessage{raw}})
	}
	groups[i].Hooks = append(groups[i].Hooks, raw)
	return groups
}
