package stopevent

import "testing"

func TestEncodeFollowUpMessage(t *testing.T) {
	// An empty follow-up is silent.
	for message, want := range map[string]string{"retry": `{"followup_message":"retry"}`, "": ""} {
		body, exit, err := encodeFollowUpMessage(&Output{followUpMessage: message})
		if string(body) != want || exit != 0 || err != nil {
			t.Errorf("encodeFollowUpMessage(%q) = (%s, %d, %v), want %q", message, body, exit, err, want)
		}
	}
}

func TestMergeFollowUpMessages(t *testing.T) {
	got := mergeFollowUpMessages(&Output{followUpMessage: "first"}, &Output{followUpMessage: "second"})
	if *got != (Output{followUpMessage: "first\n\nsecond"}) {
		t.Fatalf("mergeFollowUpMessages = %+v, want both messages joined", got)
	}
}
