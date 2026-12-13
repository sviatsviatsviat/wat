package stopevent

import "testing"

func TestStopFields_EncodeFields(t *testing.T) {
	// An empty follow-up is silent.
	for message, want := range map[string]string{"retry": `{"followup_message":"retry"}`, "": ""} {
		body, exit, err := stopFields{followUpMessage: message}.EncodeFields()
		if string(body) != want || exit != 0 || err != nil {
			t.Errorf("EncodeFields(%q) = (%s, %d, %v), want %q", message, body, exit, err, want)
		}
	}
}

func TestStopFields_MergeFields(t *testing.T) {
	merged, err := stopFields{followUpMessage: "first"}.MergeFields(stopFields{followUpMessage: "second"})
	got, ok := merged.(*Output)
	if err != nil || !ok || got.Stop() || got.Fields != (stopFields{followUpMessage: "first\n\nsecond"}) {
		t.Fatalf("MergeFields = (%+v, %v), want both messages joined", merged, err)
	}
}
