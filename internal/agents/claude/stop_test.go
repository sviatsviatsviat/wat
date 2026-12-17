package claude

import "testing"

func TestEncodeFollowUp(t *testing.T) {
	const want = `{"decision":"block","reason":"run the tests"}`
	body, exit, err := encodeFollowUp(&StopOutput{eventName: stopEventName, reason: "run the tests"})
	if string(body) != want || exit != 0 || err != nil {
		t.Fatalf("encodeFollowUp = (%s, %d, %v), want %s", body, exit, err, want)
	}
}

func TestMergeFollowUps(t *testing.T) {
	got := mergeFollowUps(&StopOutput{eventName: stopEventName, reason: "first"}, &StopOutput{reason: "second"})
	if *got != (StopOutput{eventName: stopEventName, reason: "first\n\nsecond"}) {
		t.Fatalf("mergeFollowUps = %+v, want both texts joined under the first event", got)
	}
}
