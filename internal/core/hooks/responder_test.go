package hooks

import "testing"

func TestNewResponder_Fold(t *testing.T) {
	t.Parallel()
	join := func(acc, out string) string { return acc + out }

	tests := []struct {
		name     string
		acc, out any
		want     any
	}{
		{name: "first response starts the result", acc: nil, out: "a", want: "a"},
		{name: "later responses merge into it", acc: "a", out: "b", want: "ab"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := NewResponder(join, func(string) ([]byte, int, error) { return nil, 0, nil })
			got, err := r.Fold(tt.acc, tt.out)
			if got != tt.want || err != nil {
				t.Fatalf("Fold = (%v, %v), want (%v, nil)", got, err, tt.want)
			}
		})
	}
}

func TestNewResponder_FoldWrongType(t *testing.T) {
	t.Parallel()
	r := NewResponder(func(a, _ string) string { return a }, func(string) ([]byte, int, error) { return nil, 0, nil })
	if _, err := r.Fold(nil, 1); err == nil {
		t.Fatal("Fold of another type = nil error, want a mismatch")
	}
}

func TestNewResponder_Encode(t *testing.T) {
	t.Parallel()
	r := NewResponder(func(a, _ string) string { return a }, func(s string) ([]byte, int, error) { return []byte(s), 2, nil })
	body, exit, err := r.Encode("out")
	if string(body) != "out" || exit != 2 || err != nil {
		t.Fatalf("Encode = (%s, %d, %v), want (out, 2, nil)", body, exit, err)
	}
}
