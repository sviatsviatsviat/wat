package subagentstop

import "testing"

func TestSubagentStopFields_EncodeFields(t *testing.T) {
	const want = `{"decision":"block","reason":"continue"}`
	body, exit, err := subagentStopFields{reason: "continue"}.EncodeFields()
	if string(body) != want || exit != 0 || err != nil {
		t.Fatalf("EncodeFields = (%s, %d, %v), want %s", body, exit, err, want)
	}
}

func TestSubagentStopFields_MergeFields(t *testing.T) {
	got := subagentStopFields{reason: "first"}.MergeFields(subagentStopFields{reason: "second"})
	if got.Stop() || got.Fields != (subagentStopFields{reason: "first\n\nsecond"}) {
		t.Fatalf("MergeFields = %+v, want both texts joined", got)
	}
}
