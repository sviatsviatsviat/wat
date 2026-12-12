package commentsize_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/sviatsviatsviat/wat/tools/lint/commentsize"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), commentsize.Analyzer, "a")
}
