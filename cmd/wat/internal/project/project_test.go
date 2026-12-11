package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// noFile is the start of the error of a directory with no .wat.json above it.
const noFile = "no .wat.json found from"

func TestResolveRoot(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, root)
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	empty := t.TempDir()
	// A directory named like the file is not a configuration.
	withDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(withDir, FileName), 0o755); err != nil {
		t.Fatal(err)
	}
	// The old layout is no longer a project.
	legacy := t.TempDir()
	if err := os.Mkdir(filepath.Join(legacy, ".wat"), 0o755); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		env     string
		cwd     string
		want    string
		wantErr string
	}{
		{name: "walks up from a nested directory", cwd: nested, want: root},
		{name: "found in the working directory", cwd: root, want: root},
		{name: "env names the directory that contains the file", env: root, cwd: empty, want: root},
		{name: "env without the file", env: empty, cwd: root, wantErr: FileName},
		{name: "no file above", cwd: empty, wantErr: noFile},
		{name: "a directory named .wat.json", cwd: withDir, wantErr: noFile},
		{name: "env names a directory named .wat.json", env: withDir, cwd: root, wantErr: "not a regular file"},
		{name: "a .wat directory is not a project", cwd: legacy, wantErr: noFile},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deps := DefaultDeps()
			deps.Getenv = func(key string) string {
				if key == ProjectDirEnv {
					return tt.env
				}
				return ""
			}
			deps.Getwd = func() (string, error) { return tt.cwd, nil }

			got, err := ResolveRoot(deps)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("ResolveRoot error = %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("ResolveRoot = %q, want %q", got, tt.want)
			}
		})
	}
}
