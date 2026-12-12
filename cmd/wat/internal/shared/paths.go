package shared

import (
	"path/filepath"

	sdkclaude "github.com/sviatsviatsviat/wat/internal/hookapis/claude"
	sdkcopilot "github.com/sviatsviatsviat/wat/internal/hookapis/copilot"
	sdkcursor "github.com/sviatsviatsviat/wat/internal/hookapis/cursor"
)

// WatFile is the name of the configuration file in the directory wat runs in.
const WatFile = ".wat.json"

// ConfigPath returns the well-known hook config file path for dialect under
// projectRoot. Unknown dialects return "".
func ConfigPath(dialect, projectRoot string) string {
	switch dialect {
	case sdkclaude.Dialect:
		return filepath.Join(projectRoot, ".claude", "settings.json")
	case sdkcopilot.Dialect:
		return filepath.Join(projectRoot, ".github", "hooks", "wat.json")
	case sdkcursor.Dialect:
		return filepath.Join(projectRoot, ".cursor", "hooks.json")
	default:
		return ""
	}
}
