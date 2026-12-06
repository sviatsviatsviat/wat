package consent

import (
	"strings"
	"testing"
)

func TestSettingErrors(t *testing.T) {
	if errs := GlobErrors("code", []string{"*.go", "a/**/b"}); len(errs) != 0 {
		t.Errorf("GlobErrors on valid globs = %v, want none", errs)
	}
	errs := GlobErrors("code", []string{"[", "*.go"})
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), `code: bad glob "["`) {
		t.Errorf("GlobErrors = %v, want one error for %q", errs, "[")
	}
	if errs := PatternErrors("inline", []string{`a(?=b)`, `ok`}); len(errs) != 1 || !strings.Contains(errs[0].Error(), `inline: bad pattern "a(?=b)"`) {
		t.Errorf("PatternErrors = %v, want one error for the lookahead", errs)
	}
	if errs := PatternErrors("inline", nil); len(errs) != 0 {
		t.Errorf("PatternErrors on none = %v, want none", errs)
	}
	res, err := CompileAll([]string{`a`, `b+`})
	if err != nil || len(res) != 2 || !res[1].MatchString("bb") {
		t.Errorf("CompileAll = %v, %v, want two patterns", res, err)
	}
	if _, err := CompileAll([]string{`a`, `(`}); err == nil || !strings.Contains(err.Error(), `pattern "("`) {
		t.Errorf("CompileAll with a bad pattern: error = %v", err)
	}
}
