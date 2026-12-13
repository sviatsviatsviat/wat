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
	merged, err := agentStopFields{reason: "first"}.MergeFields(agentStopFields{reason: "second"})
	got, ok := merged.(*Output)
	if err != nil || !ok || got.Stop() || got.Fields != (agentStopFields{reason: "first\n\nsecond"}) {
		t.Fatalf("MergeFields = (%+v, %v), want both texts joined", merged, err)
	}
}
