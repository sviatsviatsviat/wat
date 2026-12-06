package beforesubmitprompt

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/stopevent"
)

func TestEncode_BeforeSubmitPromptBlock(t *testing.T) {
	out, code, err := Block("blocked").Encode()
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if code != 0 {
		t.Fatalf("Block exit code = %d, want 0 (continue JSON, not exit 2)", code)
	}
	got := hooktest.Object(t, out)
	if got["continue"] != false || got["user_message"] != "blocked" {
		t.Fatalf("bad output: %s", out)
	}
}

func TestDecode_BeforeSubmitPrompt(t *testing.T) {
	e := hooktest.Decode[Event](t, Target(), `{
		"hook_event_name":"beforeSubmitPrompt",
		"conversation_id":"c1",
		"generation_id":"g1",
		"model":"gpt-5",
		"model_id":"gpt-5-high",
		"model_params":[{"id":"effort","value":"high"}],
		"cursor_version":"1.7.2",
		"workspace_roots":["/w"],
		"prompt":"hello",
		"attachments":[{"type":"file","file_path":"/w/a.go"}]
	}`)
	if e.Prompt != "hello" {
		t.Fatalf("Prompt = %q, want hello", e.Prompt)
	}
	if e.ModelID != "gpt-5-high" {
		t.Fatalf("ModelID = %q, want gpt-5-high", e.ModelID)
	}
	if len(e.ModelParams) != 1 || e.ModelParams[0].ID != "effort" || e.ModelParams[0].Value != "high" {
		t.Fatalf("ModelParams = %#v", e.ModelParams)
	}
	if len(e.Attachments) != 1 || e.Attachments[0].Type != "file" || e.Attachments[0].FilePath != "/w/a.go" {
		t.Fatalf("Attachments = %#v", e.Attachments)
	}
}

func TestMerge_BeforeSubmitPrompt(t *testing.T) {
	t.Run("continue_false_sticky", func(t *testing.T) {
		a := Block("first")
		b := output{}.WithContinue(true).WithUserMessage("second")
		merged := hooktest.Merge(t, a, b, "userMessage: overwritten by later handler")
		out := merged.(output)
		if out.Fields.cont == nil || *out.Fields.cont || out.Fields.userMessage != "second" {
			t.Fatalf("got %#v", out)
		}
		if !merged.Stop() {
			t.Fatal("continue false should stop")
		}
	})

	t.Run("later_continue_true", func(t *testing.T) {
		a := Noop()
		b := output{}.WithContinue(true)
		merged := hooktest.Merge(t, a, b)
		out := merged.(output)
		if out.Fields.cont == nil || !*out.Fields.cont {
			t.Fatalf("got %#v", out)
		}
		if merged.Stop() {
			t.Fatal("continue true should not stop")
		}
	})

	t.Run("type_mismatch", func(t *testing.T) {
		_, _, err := Noop().Merge(stopevent.Noop().(common.Output))
		if err == nil || !strings.Contains(err.Error(), "merge type mismatch") {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestStop_BeforeSubmitPrompt(t *testing.T) {
	tests := []struct {
		name string
		out  output
		want bool
	}{
		{name: "nil", out: output{}, want: false},
		{name: "true", out: output{}.WithContinue(true).(output), want: false},
		{name: "false", out: Block("x").(output), want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hooktest.AssertStops(t, tt.out, tt.want)
		})
	}
}
