package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFindFrom_walkUp(t *testing.T) {
	root := t.TempDir()
	watDir := Dir(root)
	if err := os.MkdirAll(watDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(watDir, HooksFile), []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(watDir, GoModFile), []byte("module x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}

	deps := DefaultDeps()
	got, err := FindFrom(nested, deps)
	if err != nil {
		t.Fatal(err)
	}
	if got != watDir {
		t.Fatalf("FindFrom = %q, want %q", got, watDir)
	}
}

func TestResolve_envOverrideErrors(t *testing.T) {
	deps := DefaultDeps()
	deps.Getenv = func(key string) string {
		if key == ProjectDirEnv {
			return "/does/not/exist"
		}
		return ""
	}
	deps.Stat = func(string) (os.FileInfo, error) { return nil, os.ErrNotExist }

	_, err := Resolve(deps)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), DirName) && !strings.Contains(err.Error(), ProjectDirEnv) {
		t.Fatalf("error = %q", err.Error())
	}
}

func TestMustHaveFiles_missing(t *testing.T) {
	dir := t.TempDir()
	err := MustHaveFiles(dir, DefaultDeps())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestMustHaveFiles_rejectsDirectory(t *testing.T) {
	dir := t.TempDir()
	watDir := Dir(dir)
	if err := os.MkdirAll(filepath.Join(watDir, HooksFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(watDir, GoModFile), []byte("module x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := MustHaveFiles(watDir, DefaultDeps())
	if err == nil {
		t.Fatal("expected error for non-regular hooks.go")
	}
	if !strings.Contains(err.Error(), "not a regular file") {
		t.Fatalf("error = %q", err)
	}
}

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
