package installcmd

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
)

const (
	upsertAgent = "claude"
	upsertEvent = "PreToolUse"
	upsertWat   = "/bin/wat"
)

func commandHandler(t *testing.T, command string) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(shared.ClaudeHandler{Type: "command", Command: command})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func commandsOf(t *testing.T, group shared.ClaudeMatcherGroup) []string {
	t.Helper()
	var out []string
	for _, raw := range group.Hooks {
		h, err := shared.ParseHandler[shared.ClaudeHandler](raw)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, h.Command)
	}
	return out
}

func TestUpsertClaudeGroups(t *testing.T) {
	cmd := shared.WatHookCommand(upsertWat, upsertAgent, upsertEvent)
	old := fmt.Sprintf("%s hook --agent claude --event %s", upsertWat, upsertEvent)
	group := func(matcher string, commands ...string) shared.ClaudeMatcherGroup {
		g := shared.ClaudeMatcherGroup{Matcher: matcher}
		for _, c := range commands {
			g.Hooks = append(g.Hooks, commandHandler(t, c))
		}
		return g
	}
	tests := []struct {
		name   string
		groups []shared.ClaudeMatcherGroup
		want   []shared.ClaudeMatcherGroup
	}{
		{
			name:   "keeps unrelated hooks and replaces the wat one",
			groups: []shared.ClaudeMatcherGroup{group("Bash", "echo unrelated"), group("", old, "echo keep-me")},
			want:   []shared.ClaudeMatcherGroup{group("Bash", "echo unrelated"), group("", "echo keep-me", cmd)},
		},
		{
			name:   "drops a group that held only wat",
			groups: []shared.ClaudeMatcherGroup{group("", old), group("Write", "echo unrelated")},
			want:   []shared.ClaudeMatcherGroup{group("Write", "echo unrelated"), group("", cmd)},
		},
		{
			name:   "adds wat to the first default group only",
			groups: []shared.ClaudeMatcherGroup{group("", "echo first"), group("", "echo second")},
			want:   []shared.ClaudeMatcherGroup{group("", "echo first", cmd), group("", "echo second")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := upsertClaudeGroups(tt.groups, cmd, upsertAgent, upsertEvent, upsertWat)
			if len(got) != len(tt.want) {
				t.Fatalf("group count = %d, want %d", len(got), len(tt.want))
			}
			for i, want := range tt.want {
				if got[i].Matcher != want.Matcher || !slices.Equal(commandsOf(t, got[i]), commandsOf(t, want)) {
					t.Errorf("group %d = %q %q, want %q %q", i, got[i].Matcher, commandsOf(t, got[i]), want.Matcher, commandsOf(t, want))
				}
			}
		})
	}
}
