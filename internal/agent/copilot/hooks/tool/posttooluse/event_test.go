package posttooluse

import (
	"strings"
	"testing"
)

func TestEncode_PostToolUpdatedOutput(t *testing.T) {
	out, code, err := Context("extra guidance").WithModifiedResult("rewritten").Encode()
	if err != nil || code != 0 {
		t.Fatal(err, code)
	}
	s := string(out)
	if !strings.Contains(s, `"text_result_for_llm":"rewritten"`) || !strings.Contains(s, `"additional_context":"extra guidance"`) {
		t.Fatalf("bad output: %s", out)
	}
}

func TestDecode_PostToolUseResultRaw(t *testing.T) {
	raw := `{"hook_event_name":"PostToolUse","session_id":"s","timestamp":"2026-01-01T00:00:00Z","cwd":"/w","tool_name":"view","tool_input":{},"tool_result":{"result_type":"success","text_result_for_llm":"contents"}}`
	ev, err := Target().Decode([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	post := ev.(Event)
	got := string(post.ResultRaw())
	if !strings.Contains(got, "text_result_for_llm") || !strings.Contains(got, "contents") {
		t.Fatalf("ResultRaw=%s", got)
	}
}

func TestDecode_PostToolUse(t *testing.T) {
	ev, err := Target().Decode([]byte(`{"hook_event_name":"PostToolUse","session_id":"s","timestamp":"2026-01-01T00:00:00Z","cwd":"/w","tool_name":"view","tool_input":{},"tool_result":{"result_type":"success","text_result_for_llm":"contents"}}`))
	if err != nil {
		t.Fatal(err)
	}
	e := ev.(Event)
	if e.ResultText() != "contents" {
		t.Fatalf("PostToolUse=%+v", e)
	}
}

func TestEncode_Noop(t *testing.T) {
	tests := []struct {
		name string
		out  Output
		want string
	}{
		{name: "empty", out: Noop()},
		{
			name: "replacement result only",
			out:  Noop().WithModifiedResult("rewritten"),
			want: `{"modified_result":{"result_type":"success","text_result_for_llm":"rewritten"}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, code, err := tt.out.Encode()
			if err != nil || code != 0 || string(body) != tt.want {
				t.Fatalf("Encode() = (%q, %d, %v), want (%q, 0, nil)", body, code, err, tt.want)
			}
			if tt.out.IsZero() != (tt.want == "") || tt.out.Stop() {
				t.Fatalf("IsZero() = %v, Stop() = %v", tt.out.IsZero(), tt.out.Stop())
			}
		})
	}
}
