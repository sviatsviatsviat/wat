package claude

import "testing"

func TestReconcile(t *testing.T) {
	const added = `{"type":"command","command":"cd \"$CLAUDE_PROJECT_DIR\" && wat hook --agent claude --event Stop"}`
	tests := []struct {
		name string
		file string
		want string
	}{
		{name: "empty file", file: `{}`, want: `{"hooks":{"Stop":[{"hooks":[` + added + `]}]}}`},
		{
			name: "keeps other keys and handlers and replaces wat",
			file: `{"model":"m","hooks":{"Stop":[{"matcher":"a && b","hooks":[{"type":"command","command":"echo"}]},{"extra":1,"hooks":[{"type":"command","command":"wat old"},{"type":"prompt","command":"wat prompt"}]}]}}`,
			want: `{"model":"m","hooks":{"Stop":[{"matcher":"a && b","hooks":[{"type":"command","command":"echo"}]},{"extra":1,"hooks":[{"type":"prompt","command":"wat prompt"},` + added + `]}]}}`,
		},
		{
			name: "drops a group and an event that held only wat",
			file: `{"hooks":{"PreToolUse":[{"hooks":[{"command":"cd \"$CLAUDE_PROJECT_DIR\" && wat old"}]}],"Stop":[{"if":"x","hooks":[{"command":"wat old"}]}]}}`,
			want: `{"hooks":{"Stop":[{"hooks":[` + added + `]}]}}`,
		},
		{
			name: "adds to the first default group only",
			file: `{"hooks":{"Stop":[{"hooks":[{"command":"a"}]},{"hooks":[{"command":"b"}]}]}}`,
			want: `{"hooks":{"Stop":[{"hooks":[{"command":"a"},` + added + `]},{"hooks":[{"command":"b"}]}]}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := parseConfig(t, tt.file)
			if err := reconcile(&file, isManaged, map[string]string{stopEvent: managedLine}); err != nil {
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
	if err := reconcile(&file, isManaged, nil); err == nil {
		t.Error("reconcile succeeded")
	}
}
