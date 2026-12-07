package classfile_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/sviatsviatsviat/wat/tools/lint/classfile"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), classfile.Analyzer,
		"ok", "misnamed", "colocated", "stray", "misplacedmethods", "testfiles", "generated")
}
