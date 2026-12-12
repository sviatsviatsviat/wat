package testpair_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/sviatsviatsviat/wat/tools/lint/testpair"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), testpair.Analyzer, "a", "testonly", "generated")
}
