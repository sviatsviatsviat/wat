package e2e_test

import (
	"strings"
	"testing"
)

func TestWatHook_gitCommitMsg(t *testing.T) {
	binary := buildWat(t)
	dir := moduleProject(t, map[string]string{
		"commits": `{"hooks": {"scopes": ["hook", "ci"]}}`,
	})

	tests := []struct {
		name, message          string
		wantCode               int
		wantStdout, wantStderr string
	}{
		{name: "valid message", message: "# comment\n\nfeat(hook): add a rule\n"},
		{
			name:       "invalid message",
			message:    "feat(web): add a page.\n",
			wantCode:   1,
			wantStdout: "commit message: scope must be \"hook\" or \"ci\", not \"web\"\ncommit message: subject must not end with a period\n",
		},
		{name: "empty message", wantCode: 1, wantStderr: "wat hook: empty stdin\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, code := runWatWithStdin(t, binary, dir, strings.NewReader(tt.message), cmdHook, flagAgent, "git", flagEvent, "commit-msg")
			if code != tt.wantCode || stdout != tt.wantStdout || stderr != tt.wantStderr {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q, want %d, %q and %q", code, stdout, stderr, tt.wantCode, tt.wantStdout, tt.wantStderr)
			}
		})
	}
}
