package commits

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
)

func TestCheckMessage(t *testing.T) {
	known := []string{"hook", "ci"}
	tests := []struct {
		name, message string
		scopes        []string
		want          []string
	}{
		{name: "a known scope after comments and blank lines", message: "# comment\n\nfeat(hook): add a rule\n\nBody.\n", scopes: known},
		{name: "no scope and a breaking marker", message: "refactor!: drop the option", scopes: known},
		{name: "any scope when none are configured", message: "fix(anything)!: keep it\n"},
		{name: "Windows line endings", message: "docs: say why\r\n\r\nBody\r\n"},
		{
			name:    "not a conventional commit",
			message: "Add a rule\n",
			want:    []string{`subject "Add a rule" must be "<type>: <subject>" or "<type>(<scope>): <subject>"`},
		},
		{
			name:    "nothing but comments",
			message: "\n# feat: a comment\n",
			want:    []string{`subject "" must be "<type>: <subject>" or "<type>(<scope>): <subject>"`},
		},
		{
			name:    "every problem of one subject",
			message: "feature(web): add a page. \n",
			scopes:  known,
			want: []string{
				`type must be "feat", "fix", "refactor", "test", "docs" or "chore", not "feature"`,
				`scope must be "hook" or "ci", not "web"`,
				"subject must not end with a period",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := checks.NewRepo("/r")
			repo.Stdin = strings.NewReader(tt.message)

			if err := checkMessage(repo, tt.scopes); err != nil {
				t.Fatal(err)
			}

			if got := repo.Findings(); !slices.Equal(got, tt.want) {
				t.Errorf("findings = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCheckMessage_unreadableStdin(t *testing.T) {
	boom := errors.New("boom")
	repo := checks.NewRepo("/r")
	repo.Stdin = iotest.ErrReader(boom)

	if err := checkMessage(repo, nil); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}
}
