package initcmd

import (
	"bytes"
	"errors"
	"os"
	"slices"
	"testing"
)

func TestRun(t *testing.T) {
	const content = "{\n  \"demo\": {\n    \"enabled\": true\n  }\n}\n"
	const configPath = "project-settings.json"
	statAndWrite := []string{"stat", "write"}
	tests := []struct {
		name                         string
		encodeErr, statErr, writeErr error
		wantErr                      string
		wantCalls                    []string
		wantStdout                   string
	}{
		{name: "creates the file", statErr: os.ErrNotExist, wantCalls: statAndWrite, wantStdout: "created project-settings.json\n"},
		{name: "updates an existing file", wantCalls: statAndWrite, wantStdout: "updated project-settings.json\n"},
		{
			name: "encode failure", encodeErr: errors.New("invalid settings"),
			wantErr: "wat init: invalid settings",
		},
		{
			name: "stat failure", statErr: errors.New("cannot stat"),
			wantCalls: []string{"stat"}, wantErr: "wat init: stat project-settings.json: cannot stat",
		},
		{
			name: "write failure", statErr: os.ErrNotExist, writeErr: errors.New("cannot write"),
			wantCalls: statAndWrite, wantErr: "wat init: write project-settings.json: cannot write",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var calls []string
			err := New(Deps{
				ConfigPath:   configPath,
				EncodeConfig: func() ([]byte, error) { return []byte(content), tt.encodeErr },
				Stdout:       &stdout,
				Stat: func(path string) (os.FileInfo, error) {
					calls = append(calls, "stat")
					if path != configPath {
						t.Errorf("Stat(%q), want %q", path, configPath)
					}
					return nil, tt.statErr
				},
				WriteFile: func(path string, data []byte, mode os.FileMode) error {
					calls = append(calls, "write")
					if path != configPath || string(data) != content || mode != 0o644 {
						t.Errorf("WriteFile(%q, %q, %#o), want %q, %q, 0644", path, data, mode, configPath, content)
					}
					return tt.writeErr
				},
			}).Run()

			var gotErr string
			if err != nil {
				gotErr = err.Error()
			}
			if gotErr != tt.wantErr || stdout.String() != tt.wantStdout || !slices.Equal(calls, tt.wantCalls) {
				t.Fatalf("Run = %v, stdout = %q, file operations = %q\nwant %q, %q, %q",
					err, stdout.String(), calls, tt.wantErr, tt.wantStdout, tt.wantCalls)
			}
		})
	}
}
