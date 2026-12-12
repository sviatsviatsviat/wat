package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRequire(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, FileName), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "a")
	// A directory named like the file is not a configuration.
	withDir := t.TempDir()
	for _, dir := range []string{nested, filepath.Join(withDir, FileName)} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name    string
		dir     string
		wantErr string
	}{
		{name: "holds the file", dir: root},
		{name: "no search in the parent directories", dir: nested, wantErr: "no .wat.json in " + nested},
		{name: "no file", dir: t.TempDir(), wantErr: "run \"wat init\" first"},
		{name: "a directory named .wat.json", dir: withDir, wantErr: "not a regular file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Require(tt.dir)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Require error = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}
