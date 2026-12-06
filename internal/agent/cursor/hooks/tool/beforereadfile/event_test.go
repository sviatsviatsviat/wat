package beforereadfile

import (
	"strings"
	"testing"
)

func TestEncode_Noop(t *testing.T) {
	out := Noop()
	body, code, err := out.Encode()
	if err != nil || code != 0 || len(body) != 0 {
		t.Fatalf("Encode() = (%q, %d, %v), want silent success", body, code, err)
	}
	if !out.IsZero() || out.Stop() {
		t.Fatal("empty output should have no effect on later hooks")
	}
}

func mustDecode[E any](t *testing.T, raw string) E {
	t.Helper()
	ev, err := Target().Decode([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if ev.EventName() == "" {
		t.Fatal("EventName empty")
	}
	typed, ok := ev.(E)
	if !ok {
		t.Fatalf("want %T, got %T", *new(E), ev)
	}
	return typed
}

func TestDecode_BeforeReadFile(t *testing.T) {
	mustDecode[Event](t, `{"hook_event_name":"beforeReadFile","conversation_id":"c1","file_path":"a.go","content":"package main"}`)
}

func TestEncode_BeforeReadFileDeny_userMessageExitZero(t *testing.T) {
	out, code, err := Deny("sensitive file blocked").Encode()
	if err != nil {
		t.Fatal(err)
	}
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	got := string(out)
	if !strings.Contains(got, `"permission":"deny"`) {
		t.Fatalf("missing permission deny: %s", got)
	}
	if !strings.Contains(got, `"user_message":"sensitive file blocked"`) {
		t.Fatalf("missing user_message: %s", got)
	}
	if strings.Contains(got, "agent_message") {
		t.Fatalf("beforeReadFile deny must not emit agent_message: %s", got)
	}
}

func TestEncode_BeforeReadFileSoftDeny_userMessage(t *testing.T) {
	out, code, err := SoftDeny("confirm read").Encode()
	if err != nil {
		t.Fatal(err)
	}
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	got := string(out)
	if !strings.Contains(got, `"permission":"deny"`) {
		t.Fatalf("SoftDeny must encode as deny: %s", got)
	}
	if !strings.Contains(got, `"user_message":"confirm read"`) {
		t.Fatalf("missing user_message: %s", got)
	}
	if strings.Contains(got, `"permission":"ask"`) {
		t.Fatalf("beforeReadFile must not emit ask: %s", got)
	}
	if strings.Contains(got, "agent_message") {
		t.Fatalf("beforeReadFile SoftDeny must not emit agent_message: %s", got)
	}
}

func TestEncode_BeforeReadFileDeny_stripsChainedAgentFields(t *testing.T) {
	out, code, err := Deny("sensitive").
		WithAgentMessage("agent").
		WithUpdatedInput(map[string]any{"path": "secret"}).
		Encode()
	if err != nil {
		t.Fatal(err)
	}
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	got := string(out)
	if !strings.Contains(got, `"user_message":"sensitive"`) {
		t.Fatalf("missing user_message: %s", got)
	}
	if strings.Contains(got, "agent_message") {
		t.Fatalf("beforeReadFile must omit chained agent_message: %s", got)
	}
	if strings.Contains(got, "updated_input") {
		t.Fatalf("beforeReadFile must omit chained updated_input: %s", got)
	}
}
