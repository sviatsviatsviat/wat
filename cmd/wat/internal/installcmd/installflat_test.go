package installcmd

import (
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
)

const plainCommand = "wat hook"

func TestMarshalFlatCommand_roundTrip(t *testing.T) {
	t.Parallel()
	raw, err := marshalFlatCommand("wat hook --agent copilot --event stop", "")
	if err != nil {
		t.Fatal(err)
	}
	got, ok := shared.ParseFlatCommand(raw)
	if !ok || got != "wat hook --agent copilot --event stop" {
		t.Fatalf("shared.ParseFlatCommand() = (%q, %v)", got, ok)
	}
}

func TestMarshalFlatCommand_cwd(t *testing.T) {
	t.Parallel()
	for cwd, want := range map[string]string{
		"":  `{"type":"command","command":"wat hook"}`,
		".": `{"type":"command","command":"wat hook","cwd":"."}`,
	} {
		raw, err := marshalFlatCommand(plainCommand, cwd)
		if err != nil || string(raw) != want {
			t.Errorf("marshalFlatCommand(cwd %q) = %s, %v, want %s", cwd, raw, err, want)
		}
	}
}
