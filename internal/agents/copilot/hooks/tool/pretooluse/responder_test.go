package pretooluse

import "testing"

func TestEncodeToolPermission(t *testing.T) {
	const want = `{"permission_decision":"ask","permission_decision_reason":"sure?"}`
	body, exit, err := encodeToolPermission(&Output{reason: "sure?"})
	if string(body) != want || exit != 0 || err != nil {
		t.Fatalf("encodeToolPermission = (%s, %d, %v), want %s", body, exit, err, want)
	}
}

func TestMergeToolPermissions(t *testing.T) {
	got := mergeToolPermissions(&Output{reason: "first"}, &Output{reason: "second"})
	if got.reason != "first\n\nsecond" {
		t.Fatalf("mergeToolPermissions = %+v, want both texts joined", got)
	}
}
