package hooktest

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// AssertFollowUpsJoin checks that merging two responses built by followUp, a
// follow-up or another that keeps the chain running such as an ask, joins
// their reasons in hook order, with a blank line between them, and that two
// identical reasons stay one. Neither a response nor the merged pair ends the
// hook chain. field is the encoded JSON key that carries the reason; each of
// wantAlso must also appear in the encoded body.
func AssertFollowUpsJoin[O common.Output](t *testing.T, followUp func(string) O, field string, wantAlso ...string) {
	t.Helper()
	tests := []struct{ name, first, second, want string }{
		{"two follow-ups join in hook order", firstReason, secondReason, joinedReasons},
		{"identical follow-ups are not repeated", sameReason, sameReason, sameReason},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			single := followUp(tt.first)
			AssertStops(t, single, false)
			merged := Merge(t, single, followUp(tt.second))
			AssertStops(t, merged, false)
			out := Encode(t, merged, 0)
			want, err := json.Marshal(map[string]string{field: tt.want})
			if err != nil {
				t.Fatal(err)
			}
			// Strip the braces so the pair matches inside a larger object.
			wantPair := string(want[1 : len(want)-1])
			for _, sub := range append([]string{wantPair}, wantAlso...) {
				if !strings.Contains(string(out), sub) {
					t.Fatalf("merged output = %s, want it to contain %s", out, sub)
				}
			}
		})
	}
}

// Encode requires out to encode successfully with wantExit and returns the
// encoded body for further assertions.
func Encode(t testing.TB, out common.Output, wantExit int) []byte {
	t.Helper()
	body, exit, err := out.Encode()
	if err != nil || exit != wantExit {
		t.Fatalf("Encode() = (%q, %d, %v), want exit %d and no error", body, exit, err, wantExit)
	}
	return body
}

// AssertStops checks whether a native response ends the hook chain.
func AssertStops(t testing.TB, out common.Output, want bool) {
	t.Helper()
	if got := out.Stop(); got != want {
		t.Fatalf("Stop() = %t, want %t", got, want)
	}
}

// Merge requires two native responses to merge successfully with the given
// warnings in order and returns the merged response.
func Merge(t testing.TB, a, b common.Output, wantWarnings ...string) common.Output {
	t.Helper()
	merged, warnings, err := a.Merge(b)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(warnings, wantWarnings) {
		t.Fatalf("warnings = %v, want %v", warnings, wantWarnings)
	}
	return merged
}

// Reasons the merge assertion below builds its responses from.
const (
	firstReason   = "first"
	secondReason  = "second"
	sameReason    = "same"
	joinedReasons = firstReason + "\n\n" + secondReason
)
