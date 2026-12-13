package stopevent

import "testing"

func TestFollowUpFields_EncodeFields(t *testing.T) {
	const want = `{"decision":"block","reason":"run the tests"}`
	body, exit, err := followUpFields{eventName: "Stop", reason: "run the tests"}.EncodeFields()
	if string(body) != want || exit != 0 || err != nil {
		t.Fatalf("EncodeFields = (%s, %d, %v), want %s", body, exit, err, want)
	}
}

func TestFollowUpFields_MergeFields(t *testing.T) {
	merged, err := followUpFields{reason: "first"}.MergeFields(followUpFields{reason: "second"})
	got, ok := merged.(*Output)
	if err != nil || !ok || got.Fields.reason != "first\n\nsecond" {
		t.Fatalf("MergeFields = (%+v, %v), want both texts joined", merged, err)
	}
}
