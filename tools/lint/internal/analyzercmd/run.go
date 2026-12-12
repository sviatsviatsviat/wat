package analyzercmd

import (
	"io"

	"golang.org/x/tools/go/analysis"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/cli"
)

// Run checks the module in the directory of args, "." by default, with
// analyzer and returns the exit code: 0, cli.ExitFindings when findings are
// left, or cli.ExitFailure.
func Run(analyzer *analysis.Analyzer, args []string, stdout, stderr io.Writer) int {
	fs := cli.Flags(analyzer.Name, "[-fix] [dir]", stderr)
	fix := fs.Bool("fix", false, "apply the fixes")
	if code, done := cli.Parse(fs, args); done {
		return code
	}
	dir, ok := cli.Dir(fs)
	if !ok {
		return cli.ExitFailure
	}
	findings, err := find(analyzer, dir)
	// A fix can expose another finding, and two fixes of one place take a pass
	// each.
	for pass := 0; *fix && err == nil && pass < maxPasses; pass++ {
		var changed bool
		if changed, err = apply(findings); err != nil || !changed {
			break
		}
		findings, err = find(analyzer, dir)
	}
	if err != nil {
		cli.Say(stderr, analyzer.Name+":", err)
		return cli.ExitFailure
	}
	for _, f := range findings {
		cli.Say(stdout, f)
	}
	if len(findings) > 0 {
		return cli.ExitFindings
	}
	return 0
}

const maxPasses = 10
