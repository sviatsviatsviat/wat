package initcmd

import (
	"bytes"
	"errors"
	"os"
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
)

func TestRun(t *testing.T) {
	const content = "{\n  \"demo\": {\n    \"enabled\": true\n  }\n}\n"
	const configPath = "project-settings.json"
	statAndWrite := []string{"stat", "write"}
	tests := []struct {
		name                         string
		encodeErr, statErr, writeErr error
		wantErr                      error
		wantCalls                    []string
		wantStdout, wantStderr       string
	}{
		{name: "creates the file", statErr: os.ErrNotExist, wantCalls: statAndWrite, wantStdout: "created project-settings.json\n"},
		{name: "updates an existing file", wantCalls: statAndWrite, wantStdout: "updated project-settings.json\n"},
		{
			name: "encode failure", encodeErr: errors.New("invalid settings"),
			wantErr: shared.Status(3), wantStderr: "wat init: invalid settings\n",
		},
		{
			name: "stat failure", statErr: errors.New("cannot stat"),
			wantErr: shared.Status(3), wantCalls: []string{"stat"}, wantStderr: "wat init: stat project-settings.json: cannot stat\n",
		},
		{
			name: "write failure", statErr: os.ErrNotExist, writeErr: errors.New("cannot write"),
			wantErr: shared.Status(3), wantCalls: statAndWrite, wantStderr: "wat init: write project-settings.json: cannot write\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			var calls []string
			err := New(Deps{
				ConfigPath:   configPath,
				EncodeConfig: func() ([]byte, error) { return []byte(content), tt.encodeErr },
				Stdout:       &stdout,
				Stderr:       &stderr,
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

			if err != tt.wantErr || stdout.String() != tt.wantStdout || stderr.String() != tt.wantStderr || !slices.Equal(calls, tt.wantCalls) {
				t.Fatalf("Run = %v, stdout = %q, stderr = %q, file operations = %q\nwant %v, %q, %q, %q",
					err, stdout.String(), stderr.String(), calls, tt.wantErr, tt.wantStdout, tt.wantStderr, tt.wantCalls)
			}
		})
	}
}
