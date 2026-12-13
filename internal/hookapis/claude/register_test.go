package claude

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestRegister(t *testing.T) {
	const written = `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"cd \"$CLAUDE_PROJECT_DIR\" \u0026\u0026 wat"}]}]}}`
	hooktest.CheckAgent(t, Register, "claude", 2, ".claude/settings.json", written)
}
