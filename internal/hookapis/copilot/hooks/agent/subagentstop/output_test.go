package subagentstop

import "testing"

func TestOutput_IsZero(t *testing.T) {
	if !FollowUp("").IsZero() || FollowUp("go on").IsZero() {
		t.Fatal("want only an empty follow-up to be silent")
	}
}
