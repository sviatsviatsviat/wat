package agentstop

import "testing"

func TestEncodeAgentStop(t *testing.T) {
	const want = `{"decision":"block","reason":"run the tests"}`
	body, exit, err := encodeAgentStop(&Output{reason: "run the tests"})
	if string(body) != want || exit != 0 || err != nil {
		t.Fatalf("encodeAgentStop = (%s, %d, %v), want %s", body, exit, err, want)
	}
}

func TestMergeAgentStops(t *testing.T) {
	got := mergeAgentStops(&Output{reason: "first"}, &Output{reason: "second"})
	if got.reason != "first\n\nsecond" {
		t.Fatalf("mergeAgentStops = %+v, want both texts joined", got)
	}
}
