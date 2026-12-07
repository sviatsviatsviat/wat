package dependencies

import (
	"context"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// Hooks returns the hooks of the dependencies module: the PreTool hook. It
// reads its rule from the settings of the module (NewSettings).
func Hooks() []common.Hook {
	return []common.Hook{pretool.Hook{Run: preToolRun(consent.ReadFile)}}
}

// preToolRun returns the Run of the PreTool hook: it asks the user before a
// Bash command or an Edit or Write that adds a dependency. Other tools, files
// outside the repository, files that are not manifests and calls the rule
// finds nothing in get no opinion. read supplies the current text of a
// manifest that a call changes.
func preToolRun(read consent.ReadFunc) pretool.Run {
	return func(_ context.Context, env common.Env, e pretool.Event) (*pretool.Result, error) {
		return ask(env, func(r *rule) (string, error) { return r.addition(read, env.Root(), e) })
	}
}

// ask returns the Ask result that words what judge finds in the rule of env,
// or nil when it finds nothing.
func ask(env common.Env, judge func(*rule) (string, error)) (*pretool.Result, error) {
	s, r, err := consent.RuleOf(env, newRule)
	if err != nil {
		return nil, err
	}
	why, err := judge(r)
	if why == "" || err != nil {
		return nil, err
	}
	return pretool.Ask(consent.Reason(fmt.Sprintf("Dependency guard: %s. A new dependency needs the user's approval.", why), s.Cite)), nil
}
