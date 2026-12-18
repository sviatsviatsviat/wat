package commits

import (
	"context"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agents/git"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func TestCommitMsgRun(t *testing.T) {
	known := []string{"hook", "ci"}
	tests := []struct {
		name, message string
		scopes        []string
		want          string
	}{
		{name: "a known scope after comments and blank lines", message: "# comment\n\nfeat(hook): add a rule\n\nBody.\n", scopes: known},
		{name: "no scope and a breaking marker", message: "refactor!: drop the option", scopes: known},
		{name: "any scope when none are configured", message: "fix(anything)!: keep it\n"},
		{name: "Windows line endings", message: "docs: say why\r\n\r\nBody\r\n"},
		{
			name:    "not a conventional commit",
			message: "Add a rule\n",
			want:    `commit message: subject "Add a rule" must be "<type>: <subject>" or "<type>(<scope>): <subject>"`,
		},
		{
			name:    "nothing but comments",
			message: "\n# feat: a comment\n",
			want:    `commit message: subject "" must be "<type>: <subject>" or "<type>(<scope>): <subject>"`,
		},
		{
			name:    "every problem of one subject",
			message: "feature(web): add a page. \n",
			scopes:  known,
			want: `commit message: type must be "feat", "fix", "refactor", "test", "docs" or "chore", not "feature"
commit message: scope must be "hook" or "ci", not "web"
commit message: subject must not end with a period`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := commitMsgRun(&hookSettings{Scopes: tt.scopes})(context.Background(), hooks.Env{}, git.CommitMsgEvent{Message: tt.message})
			if err != nil {
				t.Fatal(err)
			}
			var got string
			if out != nil {
				got = out.Reason()
			}
			if got != tt.want || (out == nil) != (tt.want == "") {
				t.Errorf("output = %+v with reason %q, want %q", out, got, tt.want)
			}
		})
	}
}
