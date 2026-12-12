package hookconfig

import (
	"encoding/json"
	"testing"
)

const (
	watHookCommand = "wat hook"
)

func TestParseHandler(t *testing.T) {
	t.Parallel()
	type handler struct {
		Command string `json:"command"`
	}
	got, err := ParseHandler[handler](json.RawMessage(`{"command":"wat hook"}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.Command != watHookCommand {
		t.Fatalf("Command = %q", got.Command)
	}
	empty, err := ParseHandler[handler](nil)
	if err != nil {
		t.Fatal(err)
	}
	if empty.Command != "" {
		t.Fatal("empty raw should yield zero value")
	}
}

func TestParseFlatCommand(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		raw    string
		want   string
		wantOK bool
	}{
		{name: "command type", raw: `{"type":"command","command":"wat hook"}`, want: watHookCommand, wantOK: true},
		{name: "empty type", raw: `{"command":"wat hook"}`, want: watHookCommand, wantOK: true},
		{name: "prompt type", raw: `{"type":"prompt","command":"ignored"}`, want: "", wantOK: false},
		{name: "invalid json", raw: `{`, want: "", wantOK: false},
		{name: "nil raw", raw: "", want: "", wantOK: false},
		{name: "json null", raw: `null`, want: "", wantOK: false},
		{name: "whitespace-padded json null", raw: "  null\n", want: "", wantOK: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := ParseFlatCommand(json.RawMessage(tt.raw))
			if ok != tt.wantOK || got != tt.want {
				t.Fatalf("ParseFlatCommand() = (%q, %v), want (%q, %v)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestParseFlatCommand_nilRaw(t *testing.T) {
	t.Parallel()
	got, ok := ParseFlatCommand(nil)
	if ok || got != "" {
		t.Fatalf("ParseFlatCommand(nil) = (%q, %v), want (\"\", false)", got, ok)
	}
}

func TestMarshalFlatCommand_roundTrip(t *testing.T) {
	t.Parallel()
	raw, err := MarshalFlatCommand("wat hook --agent copilot --event stop", "")
	if err != nil {
		t.Fatal(err)
	}
	got, ok := ParseFlatCommand(raw)
	if !ok || got != "wat hook --agent copilot --event stop" {
		t.Fatalf("ParseFlatCommand() = (%q, %v)", got, ok)
	}
}

func TestMarshalFlatCommand_cwd(t *testing.T) {
	t.Parallel()
	for cwd, want := range map[string]string{
		"":  `{"type":"command","command":"wat hook"}`,
		".": `{"type":"command","command":"wat hook","cwd":"."}`,
	} {
		raw, err := MarshalFlatCommand(watHookCommand, cwd)
		if err != nil || string(raw) != want {
			t.Errorf("MarshalFlatCommand(cwd %q) = %s, %v, want %s", cwd, raw, err, want)
		}
	}
}
