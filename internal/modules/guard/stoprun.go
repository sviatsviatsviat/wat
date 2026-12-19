package guard

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

const followUpHead = "Guard check: the work tree has uncommitted changes that need the user's consent:"

func followUp(ctx context.Context, repo consent.Repo, r *rule, cite, state string) (string, error) {
	changes, err := repo.Changes(ctx, headRev)
	if errors.Is(err, branch.ErrNoBase) {
		return "", fmt.Errorf("the guard module compares with HEAD, but the repository has no commit: %w", err)
	}
	if err != nil {
		return "", err
	}
	found := r.findings(changes)
	if len(found) == 0 {
		return "", nil
	}
	reported, err := consent.ReadReported(ctx, repo, state)
	if err != nil {
		return "", err
	}
	fresh := slices.DeleteFunc(slices.Clone(found), func(f finding) bool { return reported[f.key] })
	if len(fresh) == 0 {
		return "", nil
	}
	keys := make([]string, len(found))
	for i, f := range found {
		keys[i] = f.key
	}
	if err := consent.WriteReported(ctx, repo, state, keys); err != nil {
		return "", err
	}
	lines := []string{followUpHead}
	for _, f := range fresh {
		lines = append(lines, "- "+f.text)
	}
	lines = append(lines, consent.Reason(consent.FollowUpTail, cite))
	return strings.Join(lines, "\n"), nil
}

func report(ctx context.Context, repo consent.Repo, s *hookSettings, state string) (string, error) {
	r, err := newRule(s)
	if err != nil || r.empty() {
		return "", err
	}
	return followUp(ctx, repo, r, s.Cite, state)
}

func stopRun(s *hookSettings, newRepo func(root string) consent.Repo) portable.StopRun {
	return func(ctx context.Context, env hooks.Env, e portable.StopEvent) (*portable.StopResult, error) {
		if consent.Continuing(e) {
			return nil, nil
		}
		text, err := report(ctx, newRepo(env.Root), s, moduleName)
		if err != nil || text == "" {
			return nil, err
		}
		return portable.FollowUp(text), nil
	}
}
