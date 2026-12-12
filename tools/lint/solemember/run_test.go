package solemember

import "testing"

func TestPlatformSuffix(t *testing.T) {
	tests := map[string]string{
		"open":             "",
		"linux":            "",
		"open_unix":        "",
		"open_linux":       "_linux",
		"open_windows":     "_windows",
		"open_zos":         "_zos",
		"open_arm64":       "_arm64",
		"open_sparc64":     "_sparc64",
		"open_linux_amd64": "_linux_amd64",
		"open_file_darwin": "_darwin",
	}
	for stem, want := range tests {
		if got := platformSuffix(stem); got != want {
			t.Errorf("platformSuffix(%q) = %q, want %q", stem, got, want)
		}
	}
}
