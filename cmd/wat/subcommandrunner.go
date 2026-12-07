package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

type subcommandRunner struct {
	name    string
	summary string
	// usage is what follows "wat <name>" in the usage line; empty means "[flags]".
	usage  string
	long   string
	fs     *flag.FlagSet
	shared *sharedFlags
	run    func() int
}

func (c *subcommandRunner) execute(args []string) int {
	c.fs.SetOutput(io.Discard)
	c.fs.Usage = func() {}

	if err := c.fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, c.helpText())
			return exitOK
		}

		_, _ = fmt.Fprintf(stderr, "wat %s: %v\n\n", c.name, err)
		_, _ = fmt.Fprint(stderr, c.helpText())
		return exitUsage
	}

	if code := validateSharedFlags(c.name, c.shared); code != exitOK {
		return code
	}

	return c.run()
}

func (c *subcommandRunner) helpText() string {
	var b strings.Builder
	fmt.Fprintf(&b, "wat %s — %s\n\n", c.name, c.summary)
	usage := c.usage
	if usage == "" {
		usage = "[flags]"
	}
	fmt.Fprintf(&b, "Usage:\n\n\twat %s %s\n\n", c.name, usage)
	if c.long != "" {
		fmt.Fprintf(&b, "%s\n\n", c.long)
	}
	if c.fs != nil {
		anyFlags := false
		c.fs.VisitAll(func(*flag.Flag) { anyFlags = true })

		if anyFlags {
			fmt.Fprint(&b, "Flags:\n\n")
			tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
			c.fs.VisitAll(func(f *flag.Flag) {
				_, _ = fmt.Fprintf(tw, "  -%s\t%s\n", f.Name, f.Usage)
			})
			_ = tw.Flush()
			fmt.Fprint(&b, "\n")
		}
	}
	return b.String()
}
