package agentstop

import "testing"

func TestAgentStopFields_EncodeFields(t *testing.T) {
	const want = `{"decision":"block","reason":"run the tests"}`
	body, exit, err := agentStopFields{reason: "run the tests"}.EncodeFields()
	if string(body) != want || exit != 0 || err != nil {
		t.Fatalf("EncodeFields = (%s, %d, %v), want %s", body, exit, err, want)
	}
}

func TestAgentStopFields_MergeFields(t *testing.T) {
	got := agentStopFields{reason: "first"}.MergeFields(agentStopFields{reason: "second"})
	if got.Stop() || got.Fields != (agentStopFields{reason: "first\n\nsecond"}) {
		t.Fatalf("MergeFields = %+v, want both texts joined", got)
	}
}
