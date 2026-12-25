package claude

import "testing"

func TestReconcile(t *testing.T) {
	tests := []struct {
		name string
		file string
		want string
	}{
		{name: "empty file", file: `{}`, want: `{"hooks":{}}`},
		{
			name: "keeps other keys and handlers and removes wat",
			file: `{"model":"m","hooks":{"Stop":[{"matcher":"a && b","hooks":[{"type":"command","command":"echo"}]},{"extra":1,"hooks":[{"type":"command","command":"wat old"},{"type":"prompt","command":"wat prompt"}]}]}}`,
			want: `{"model":"m","hooks":{"Stop":[{"matcher":"a && b","hooks":[{"type":"command","command":"echo"}]},{"extra":1,"hooks":[{"type":"prompt","command":"wat prompt"}]}]}}`,
		},
		{
			name: "drops a group and an event that held only wat",
			file: `{"hooks":{"PreToolUse":[{"hooks":[{"command":"cd \"$CLAUDE_PROJECT_DIR\" && wat old"}]}],"Stop":[{"if":"x","hooks":[{"command":"wat old"}]},{"hooks":[{"command":"a"}]}]}}`,
			want: `{"hooks":{"Stop":[{"hooks":[{"command":"a"}]}]}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := parseConfig(t, tt.file)
			if err := reconcile(&file, isManaged); err != nil {
				t.Fatal(err)
			}
			got, err := file.MarshalJSON()
			if err != nil || string(got) != tt.want {
				t.Fatalf("Reconcile = %s, %v, want %s", got, err, tt.want)
			}
		})
	}
}

func TestReconcile_malformed(t *testing.T) {
	file := parseConfig(t, `{"hooks":[]}`)
	if err := reconcile(&file, isManaged); err == nil {
		t.Error("reconcile succeeded")
	}
}
