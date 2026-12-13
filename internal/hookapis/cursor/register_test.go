package cursor

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestRegister(t *testing.T) {
	const written = `{"version":1,"hooks":{"Stop":[{"type":"command","command":"wat"}]}}`
	hooktest.CheckAgent(t, Register, "cursor", 2, ".cursor/hooks.json", written)
}
