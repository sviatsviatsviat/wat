package solemember_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/sviatsviatsviat/wat/tools/lint/solemember"
)

func TestAnalyzer(t *testing.T) {
	// The platform fixtures load only when they match the build target.
	t.Setenv("GOOS", "linux")
	t.Setenv("GOARCH", "amd64")
	analysistest.Run(t, analysistest.TestData(), solemember.Analyzer, "ok", "misnamed", "generated")
}
