package shared

import (
	"path/filepath"
	"testing"

	sdkclaude "github.com/sviatsviatsviat/wat/internal/hookapis/claude"
	sdkcopilot "github.com/sviatsviatsviat/wat/internal/hookapis/copilot"
	sdkcursor "github.com/sviatsviatsviat/wat/internal/hookapis/cursor"
)

func TestConfigPath(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "project")
	tests := []struct {
		dialect string
		want    string
	}{
		{dialect: sdkclaude.Dialect, want: filepath.Join(root, ".claude", "settings.json")},
		{dialect: sdkcopilot.Dialect, want: filepath.Join(root, ".github", "hooks", "wat.json")},
		{dialect: sdkcursor.Dialect, want: filepath.Join(root, ".cursor", "hooks.json")},
		{dialect: "unknown", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.dialect, func(t *testing.T) {
			if got := ConfigPath(tt.dialect, root); got != tt.want {
				t.Fatalf("ConfigPath(%q) = %q, want %q", tt.dialect, got, tt.want)
			}
		})
	}
}
