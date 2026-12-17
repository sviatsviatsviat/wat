package claude

import "testing"

func TestEncodeFollowUp(t *testing.T) {
	const want = `{"decision":"block","reason":"run the tests"}`
	body, exit, err := encodeFollowUp(Stop)(Stop.Output("run the tests"))
	if string(body) != want || exit != 0 || err != nil {
		t.Fatalf("encodeFollowUp = (%s, %d, %v), want %s", body, exit, err, want)
	}
}
