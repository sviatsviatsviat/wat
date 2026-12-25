package checks

import "testing"

func TestWarning_String(t *testing.T) {
	const check, message = "m.c", "gone"
	tests := []struct {
		name    string
		warning Warning
		want    string
	}{
		{name: "a line", warning: Warning{Check: check, File: "a.go", Line: 3, Message: message}, want: "m.c: warning: a.go:3: gone"},
		{name: "no line", warning: Warning{Check: check, File: "a.go", Message: message}, want: "m.c: warning: a.go: gone"},
		{name: "a file whose name breaks the line", warning: Warning{Check: check, File: "a\r::error::b", Line: 1, Message: message}, want: `m.c: warning: "a\r::error::b":1: gone`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.warning.String(); got != tt.want {
				t.Fatalf("String = %q, want %q", got, tt.want)
			}
		})
	}
}
