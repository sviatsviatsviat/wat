package main

import (
	"io"
	"os"
	"os/exec"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/cli"
)

func main() {
	cli.Main(func(args []string, stdout, stderr io.Writer) int {
		output := func(cmd *exec.Cmd) ([]byte, error) {
			cmd.Stderr = stderr
			return cmd.Output()
		}
		return run(args, os.Getenv("GITHUB_ACTIONS") == "true", output, stdout, stderr)
	})
}
