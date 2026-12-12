package checkrun

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

func selectChecks(checks []checksapi.Check, args []string) ([]checksapi.Check, error) {
	for _, arg := range args {
		if err := checkArg(checks, arg); err != nil {
			return nil, err
		}
	}

	var out []checksapi.Check
	for _, c := range checks {
		named := func(arg string) bool { return matches(arg, c.Name) }
		if c.Enabled() && (len(args) == 0 || slices.ContainsFunc(args, named)) {
			out = append(out, c)
		}
	}
	return out, nil
}

func checkArg(checks []checksapi.Check, arg string) error {
	i := slices.IndexFunc(checks, func(c checksapi.Check) bool { return matches(arg, c.Name) })
	switch {
	case i < 0:
		return fmt.Errorf("no check matches %q: want module.check or module.*", arg)
	case arg == checks[i].Name && !checks[i].Enabled():
		return fmt.Errorf("check %s is not enabled in .wat.json", arg)
	}
	return nil
}

func matches(arg, name string) bool {
	if module, ok := strings.CutSuffix(arg, ".*"); ok {
		return strings.HasPrefix(name, module+".")
	}
	return arg == name
}
