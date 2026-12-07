package consent

import (
	"strings"
	"testing"
)

func TestSettingChecks(t *testing.T) {
	for _, glob := range []string{"*.go", "a/**/b"} {
		if err := GlobCheck(glob); err != nil {
			t.Errorf("GlobCheck(%q) = %v, want nil", glob, err)
		}
	}
	if err := GlobCheck("["); err == nil || !strings.Contains(err.Error(), `bad glob "["`) {
		t.Errorf("GlobCheck(%q) = %v, want a bad glob error", "[", err)
	}
	if err := PatternCheck(`a(?=b)`); err == nil || !strings.Contains(err.Error(), `bad pattern "a(?=b)"`) {
		t.Errorf("PatternCheck = %v, want an error for the lookahead", err)
	}
	if err := PatternCheck(`ok`); err != nil {
		t.Errorf("PatternCheck on a valid pattern = %v, want nil", err)
	}
	res, err := CompileAll([]string{`a`, `b+`})
	if err != nil || len(res) != 2 || !res[1].MatchString("bb") {
		t.Errorf("CompileAll = %v, %v, want two patterns", res, err)
	}
	if _, err := CompileAll([]string{`a`, `(`}); err == nil || !strings.Contains(err.Error(), `pattern "("`) {
		t.Errorf("CompileAll with a bad pattern: error = %v", err)
	}
}
