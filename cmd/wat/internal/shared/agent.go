package shared

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// FindAgent returns the agent of agents that name selects, ignoring case and
// surrounding space.
func FindAgent(agents *common.Registry, name string) (common.Agent, error) {
	all := agents.Agents()
	i := slices.IndexFunc(all, func(a common.Agent) bool { return strings.EqualFold(a.Name, strings.TrimSpace(name)) })
	if i < 0 {
		return common.Agent{}, fmt.Errorf("unknown agent dialect %q (want %s)", name, AgentChoice(all))
	}
	return all[i], nil
}

// AgentChoice lists the names of agents, then other, as the choice an error
// message offers: "claude, copilot, or cursor".
func AgentChoice(agents []common.Agent, other ...string) string {
	var names []string
	for _, a := range agents {
		names = append(names, a.Name)
	}
	names = append(names, other...)
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	last := len(names) - 1
	return fmt.Sprintf("%s, or %s", strings.Join(names[:last], ", "), names[last])
}
