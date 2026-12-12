package shared

import (
	"testing"

	sdkclaude "github.com/sviatsviatsviat/wat/internal/hookapis/claude"
	sdkcopilot "github.com/sviatsviatsviat/wat/internal/hookapis/copilot"
	sdkcursor "github.com/sviatsviatsviat/wat/internal/hookapis/cursor"
)

const (
	nameClaude  = "claude"
	nameCopilot = "copilot"
	nameCursor  = "cursor"
)

func TestParseDialect(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: nameClaude, in: nameClaude, want: sdkclaude.Dialect},
		{name: "claude-code alias", in: "claude-code", want: sdkclaude.Dialect},
		{name: "claudecode alias", in: "claudecode", want: sdkclaude.Dialect},
		{name: nameCopilot, in: nameCopilot, want: sdkcopilot.Dialect},
		{name: "github-copilot alias", in: "github-copilot", want: sdkcopilot.Dialect},
		{name: "gh alias", in: "gh", want: sdkcopilot.Dialect},
		{name: nameCursor, in: nameCursor, want: sdkcursor.Dialect},
		{name: "trimmed whitespace", in: "  CURSOR  ", want: sdkcursor.Dialect},
		{name: "unknown", in: "vscode", want: ""},
		{name: "empty", in: "", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseDialect(tt.in); got != tt.want {
				t.Fatalf("ParseDialect(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestValidateDialect(t *testing.T) {
	if err := ValidateDialect(""); err != nil {
		t.Fatalf("empty: %v", err)
	}
	if err := ValidateDialect(nameClaude); err != nil {
		t.Fatalf("claude: %v", err)
	}
	if err := ValidateDialect("nosuch"); err == nil {
		t.Fatal("expected error for unknown agent")
	}
}
