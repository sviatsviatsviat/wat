package portable_test

import (
	"testing"

	cursorportable "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/portable"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestManifest(t *testing.T) {
	hooktest.CheckAgentManifest(t, "cursor", cursorportable.Manifest())
}
