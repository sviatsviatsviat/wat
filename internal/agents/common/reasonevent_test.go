package common

import "testing"

type marker struct{}

func TestReasonEvent_Target(t *testing.T) {
	got := NewReasonEvent[marker]("agent", "Name").Target()
	if got.Agent != "agent" || got.Event != "Name" {
		t.Fatalf("Target = %+v, want agent and Name", got)
	}
}

func TestReasonResponder(t *testing.T) {
	event := NewReasonEvent[marker]("agent", "Name")
	first, second := event.Output("first"), event.Output("second")
	r := ReasonResponder(func(o *ReasonOutput[marker]) ([]byte, int, error) { return []byte(o.Reason()), 7, nil })

	acc, stop, err := r.Fold(nil, first)
	if err != nil || stop {
		t.Fatalf("Fold of the first = %v, stop %t", err, stop)
	}
	acc, stop, err = r.Fold(acc, second)
	body, exit, encodeErr := r.Encode(acc)
	if err != nil || stop || encodeErr != nil || string(body) != "first\n\nsecond" || exit != 7 || first.Reason() != "first" || second.Reason() != "second" {
		t.Fatalf("Fold = (%v, stop %t), Encode = (%q, %d, %v), want both reasons joined and the encoder's exit, with neither input changed", err, stop, body, exit, encodeErr)
	}
}
