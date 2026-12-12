package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRead_errors(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   string
	}{
		{name: "invalid JSON", config: `{"gh": `, want: `.wat.json: jsontext: unexpected EOF within "/gh" after offset 7`},
		{name: "an empty file", config: " ", want: ".wat.json: jsontext: unexpected EOF after offset 1"},
		{name: "a repeated module", config: `{"gh": {}, "gh": {}}`, want: `.wat.json: jsontext: duplicate object member name "gh"`},
		{name: "a repeated key inside a module", config: `{"gh": {"size": {"limit": 1, "limit": 2}}}`, want: `.wat.json: jsontext: duplicate object member name "limit" within "/gh/size"`},
		{name: "trailing text", config: `{} x`, want: ".wat.json: jsontext: invalid character 'x' after top-level value after offset 3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Read(writeConfig(t, tt.config))
			if err == nil || err.Error() != tt.want {
				t.Fatalf("Read error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestRead_readError(t *testing.T) {
	// A directory where the file belongs cannot be read on any platform.
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".wat.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := Read(root)
	if err == nil || !strings.HasPrefix(err.Error(), "read ") {
		t.Fatalf("Read error = %v, want a read error", err)
	}
}

func TestRead_missingFileIsAnEmptyObject(t *testing.T) {
	file, err := Read(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Validate(); err != nil {
		t.Fatalf("Validate of no module = %v", err)
	}
}
