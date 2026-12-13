package copilot

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestRegister(t *testing.T) {
	const written = `{"version":1,"hooks":{"Stop":[{"type":"command","command":"wat","cwd":"."}]}}`
	hooktest.CheckAgent(t, Register, "copilot", 1, ".github/hooks/wat.json", written)
}
