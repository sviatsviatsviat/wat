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
	merged, err := subagentStopFields{reason: "first"}.MergeFields(subagentStopFields{reason: "second"})
	got, ok := merged.(*Output)
	if err != nil || !ok || got.Stop() || got.Fields != (subagentStopFields{reason: "first\n\nsecond"}) {
		t.Fatalf("MergeFields = (%+v, %v), want both texts joined", merged, err)
	}
}
