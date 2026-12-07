package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/cli"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":  "module m\n\ngo 1.27\n",
		"main.go": "package main\n\nfunc Dead() {}\n\nfunc main() {}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	tests := []struct {
		name       string
		args       []string
		want       int
		wantStdout string
		wantStderr string
	}{
		{name: "findings", args: []string{dir}, want: cli.ExitFindings, wantStdout: "exported func Dead is used by no non-test code"},
		{name: "skipped", args: []string{"-skip", ".", dir}, want: 0},
		{name: "no module", args: []string{filepath.Join(dir, "nosuch")}, want: cli.ExitFailure, wantStderr: "deadexport:"},
		{name: "two directories", args: []string{dir, dir}, want: cli.ExitFailure, wantStderr: "usage:"},
		{name: "help", args: []string{"-h"}, want: 0, wantStderr: "usage:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := run(tt.args, &stdout, &stderr)

			if code != tt.want {
				t.Fatalf("exit = %d, want %d; stderr = %q", code, tt.want, stderr.String())
			}
			if (tt.wantStdout == "") != (stdout.Len() == 0) || !strings.Contains(stdout.String(), tt.wantStdout) {
				t.Errorf("stdout = %q, want %q", stdout.String(), tt.wantStdout)
			}
			if (tt.wantStderr == "") != (stderr.Len() == 0) || !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}
