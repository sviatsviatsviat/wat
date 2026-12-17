package common

import "testing"

func TestNewResponder_Fold(t *testing.T) {
	t.Parallel()
	join := func(acc, out string) string { return acc + out }
	stopOnX := func(s string) bool { return s == "x" }

	tests := []struct {
		name     string
		stop     func(string) bool
		acc, out any
		want     any
		wantStop bool
	}{
		{name: "first response starts the result", acc: nil, out: "a", want: "a"},
		{name: "later responses merge into it", acc: "a", out: "b", want: "ab"},
		{name: "stop ends the run", stop: stopOnX, acc: nil, out: "x", want: "x", wantStop: true},
		{name: "nil stop never ends it", acc: nil, out: "x", want: "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := NewResponder(join, tt.stop, func(string) ([]byte, int, error) { return nil, 0, nil })
			got, stop, err := r.Fold(tt.acc, tt.out)
			if got != tt.want || stop != tt.wantStop || err != nil {
				t.Fatalf("Fold = (%v, %t, %v), want (%v, %t, nil)", got, stop, err, tt.want, tt.wantStop)
			}
		})
	}
}

func TestNewResponder_FoldWrongType(t *testing.T) {
	t.Parallel()
	r := NewResponder(func(a, _ string) string { return a }, nil, func(string) ([]byte, int, error) { return nil, 0, nil })
	if _, _, err := r.Fold(nil, 1); err == nil {
		t.Fatal("Fold of another type = nil error, want a mismatch")
	}
}

func TestNewResponder_Encode(t *testing.T) {
	t.Parallel()
	r := NewResponder(func(a, _ string) string { return a }, nil, func(s string) ([]byte, int, error) { return []byte(s), 2, nil })
	body, exit, err := r.Encode("out")
	if string(body) != "out" || exit != 2 || err != nil {
		t.Fatalf("Encode = (%s, %d, %v), want (out, 2, nil)", body, exit, err)
	}
}
