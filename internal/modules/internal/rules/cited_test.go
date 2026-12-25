package rules

import "testing"

func TestCited(t *testing.T) {
	for cite, want := range map[string]string{"": "text", "(rule)": "text (rule)"} {
		if got := Cited("text", cite); got != want {
			t.Errorf("Cited(text, %q) = %q, want %q", cite, got, want)
		}
	}
}
