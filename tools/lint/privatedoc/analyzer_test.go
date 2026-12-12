package privatedoc_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/sviatsviatsviat/wat/tools/lint/privatedoc"
)

func TestAnalyzer(t *testing.T) {
	analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), privatedoc.Analyzer, "a")
}
