package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/sviatsviatsviat/wat/tools/lint/commentchurn"
	"github.com/sviatsviatsviat/wat/tools/lint/internal/cli"
)

func run(args []string, annotate bool, output outputFunc, stdout, stderr io.Writer) int {
	fs := cli.Flags("commentchurn", "[dir]", stderr)
	if code, done := cli.Parse(fs, args); done {
		return code
	}
	dir, ok := cli.Dir(fs)
	if !ok {
		return cli.ExitFailure
	}
	changes, err := changesIn(output, dir)
	var findings []commentchurn.Finding
	if err == nil {
		findings, err = commentchurn.Find(changes)
	}
	if err != nil {
		cli.Say(stderr, "commentchurn:", err)
		return cli.ExitFailure
	}
	for _, f := range findings {
		cli.Say(stdout, warning(f, annotate))
	}
	return 0
}

func warning(f commentchurn.Finding, annotate bool) string {
	switch {
	case annotate && f.Path != "":
		return fmt.Sprintf("::warning file=%s,line=%d::%s", f.Path, f.Line, f.Message)
	case annotate:
		return "::warning::" + f.Message
	case f.Path != "":
		return fmt.Sprintf("warning: %s:%d: %s", f.Path, f.Line, f.Message)
	}
	return "warning: " + f.Message
}

type outputFunc func(cmd *exec.Cmd) ([]byte, error)

func changesIn(output outputFunc, dir string) (changes []commentchurn.Change, err error) {
	git := func(cmd *exec.Cmd) (string, error) {
		cmd.Dir = dir
		out, err := output(cmd)
		if err != nil {
			return "", fmt.Errorf("%s: %w", strings.Join(cmd.Args, " "), err)
		}
		return string(out), nil
	}
	base, err := git(exec.Command("git", "merge-base", "origin/main", "HEAD"))
	if err != nil {
		return nil, err
	}
	diff, err := git(exec.Command("git", "diff", "--merge-base", "origin/main",
		"--name-status", "--no-renames", "--relative", "-z", "--", "*.go"))
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	// Status and path alternate, each ended by NUL.
	fields := strings.Split(diff, "\x00")
	for i := 0; i+1 < len(fields); i += 2 {
		status, name := fields[i], fields[i+1]
		if strings.Contains("/"+name, "/testdata/") {
			continue
		}
		change := commentchurn.Change{Path: name}
		if status != "A" {
			show := exec.Command("git", "cat-file", "--batch")
			show.Stdin = strings.NewReader(fmt.Sprintf("%s:./%s\n", strings.TrimSpace(base), name))
			object, err := git(show)
			if err != nil {
				return nil, err
			}
			// A header line precedes the text, and a newline follows it.
			_, text, _ := bytes.Cut([]byte(object), []byte("\n"))
			change.Old = bytes.TrimSuffix(text, []byte("\n"))
		}
		if status != "D" {
			if change.New, err = root.ReadFile(name); err != nil {
				return nil, err
			}
		}
		changes = append(changes, change)
	}
	return changes, nil
}
