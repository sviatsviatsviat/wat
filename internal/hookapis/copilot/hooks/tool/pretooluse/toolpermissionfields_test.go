package pretooluse

import "testing"

func TestToolPermissionFields_EncodeFields(t *testing.T) {
	const want = `{"permission_decision":"ask","permission_decision_reason":"sure?"}`
	body, exit, err := toolPermissionFields{reason: "sure?"}.EncodeFields()
	if string(body) != want || exit != 0 || err != nil {
		t.Fatalf("EncodeFields = (%s, %d, %v), want %s", body, exit, err, want)
	}
}

func TestToolPermissionFields_MergeFields(t *testing.T) {
	merged, err := toolPermissionFields{reason: "first"}.MergeFields(toolPermissionFields{reason: "second"})
	got, ok := merged.(*Output)
	if err != nil || !ok || got.Fields.reason != "first\n\nsecond" {
		t.Fatalf("MergeFields = (%+v, %v), want both texts joined", merged, err)
	}
}
