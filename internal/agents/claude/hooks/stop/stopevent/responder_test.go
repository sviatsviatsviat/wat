package stopevent

import "testing"

func TestEncodeFollowUp(t *testing.T) {
	const want = `{"decision":"block","reason":"run the tests"}`
	body, exit, err := encodeFollowUp(&Output{eventName: hookEventName, reason: "run the tests"})
	if string(body) != want || exit != 0 || err != nil {
		t.Fatalf("encodeFollowUp = (%s, %d, %v), want %s", body, exit, err, want)
	}
}

func TestMergeFollowUps(t *testing.T) {
	got := mergeFollowUps(&Output{eventName: hookEventName, reason: "first"}, &Output{reason: "second"})
	if *got != (Output{eventName: hookEventName, reason: "first\n\nsecond"}) {
		t.Fatalf("mergeFollowUps = %+v, want both texts joined under the first event", got)
	}
}
