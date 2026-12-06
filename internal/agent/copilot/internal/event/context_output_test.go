package event

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestContextResult_EncodeAndMerge(t *testing.T) {
	a := ContextResult("one")
	b := ContextResult("two")
	merged := hooktest.Merge(t, a, b)
	out, exit, err := merged.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if exit != 0 {
		t.Fatalf("exit = %d", exit)
	}
	want := `{"additional_context":"one\n\ntwo"}`
	if string(out) != want {
		t.Fatalf("Encode() = %s, want %s", out, want)
	}
	if !ContextResult("").IsZero() {
		t.Fatal("empty ContextResult should be zero")
	}
}
