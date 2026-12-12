package classfile

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), analyzer,
		"ok", "misnamed", "colocated", "stray", "misplacedmethods", "testfiles", "generated")
}
