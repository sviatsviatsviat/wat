package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDir(t *testing.T) {
	if got := Dir("/project"); got != filepath.Join("/project", DirName) {
		t.Fatalf("Dir = %q", got)
	}
}

func TestResolveRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(Dir(root), 0o755); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	empty := t.TempDir()

	tests := []struct {
		name    string
		env     string
		cwd     string
		want    string
		wantErr string
	}{
		{name: "walks up from a nested directory", cwd: nested, want: root},
		{name: "found in the working directory", cwd: root, want: root},
		{name: "env names the root", env: root, cwd: empty, want: root},
		{name: "env without .wat", env: empty, cwd: root, wantErr: DirName},
		{name: "no .wat above", cwd: empty, wantErr: "no .wat/ directory found"},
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

func TestResolveRoot_dirIsAFile(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(Dir(root), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	deps := DefaultDeps()
	deps.Getenv = func(string) string { return root }

	_, err := ResolveRoot(deps)
	if err == nil || !strings.Contains(err.Error(), "not a directory") {
		t.Fatalf("ResolveRoot error = %v, want not a directory", err)
	}
}
