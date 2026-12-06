package portable_test

import (
	"testing"

	copilotportable "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/portable"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestManifest(t *testing.T) {
	hooktest.CheckAgentManifest(t, "copilot", copilotportable.Manifest())
}
