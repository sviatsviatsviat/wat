package shared

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func fakeAgents(names ...string) *common.Registry {
	var r common.Registry
	for _, name := range names {
		r.Add(common.Agent{Name: name})
	}
	return &r
}

func TestFindAgent(t *testing.T) {
	agents := fakeAgents("alpha", "beta", "gamma")
	for in, want := range map[string]string{"alpha": "alpha", "  GAMMA  ": "gamma"} {
		if got, err := FindAgent(agents, in); err != nil || got.Name != want {
			t.Errorf("FindAgent(%q) = %q, %v, want %q", in, got.Name, err, want)
		}
	}
	for _, in := range []string{"", "delta"} {
		if _, err := FindAgent(agents, in); err == nil {
			t.Errorf("FindAgent(%q) found an agent", in)
		}
	}
	_, err := FindAgent(agents, "delta")
	if want := `unknown agent dialect "delta" (want alpha, beta, or gamma)`; err.Error() != want {
		t.Errorf("error = %q, want %q", err, want)
	}
}

func TestAgentChoice(t *testing.T) {
	two := fakeAgents("alpha", "beta").Agents()
	for got, want := range map[string]string{
		AgentChoice(nil):        "",
		AgentChoice(nil, "all"): "all",
		AgentChoice(two, "all"): "alpha, beta, or all",
	} {
		if got != want {
			t.Errorf("AgentChoice = %q, want %q", got, want)
		}
	}
}
