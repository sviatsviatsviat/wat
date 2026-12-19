package guard

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

func commitGate(ctx context.Context, env hooks.Env, r *rule, cite string, newRepo func(root string) consent.Repo, command string) (*portable.PreToolResult, error) {
	// The gate keeps no record: a denied commit asks again.
	if !isGitCommit(command) {
		return nil, nil
	}
	changes, err := newRepo(env.Root).Changes(ctx, headRev)
	if err != nil {
		return nil, err
	}
	found := r.findings(changes)
	if len(found) == 0 {
		return nil, nil
	}
	texts := make([]string, len(found))
	for i, f := range found {
		texts[i] = f.text
	}
	return portable.Ask(consent.Reason(fmt.Sprintf("Guard: committing changes that need the user's consent: %s.", strings.Join(texts, "; ")), cite)), nil
}

func isGitCommit(command string) bool {
	// No shell is parsed: a quote stuck to git hides it, a quoted argument does not.
	fields := strings.Fields(command)
	for i, f := range fields {
		if strings.TrimSuffix(path.Base(f), ".exe") != "git" {
			continue
		}
		if gitSubcommand(fields[i+1:]) == "commit" {
			return true
		}
	}
	return false
}

func gitSubcommand(args []string) string {
	// -C and -c take a value, which is not the subcommand.
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "-C" || args[i] == "-c":
			i++
		case strings.HasPrefix(args[i], "-"):
		default:
			return args[i]
		}
	}
	return ""
}
