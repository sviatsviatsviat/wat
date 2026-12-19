package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// New returns the Runner of an agent with its events' decoders and responders by
// Target. failClosedExit is the exit code that denies, for a Call that fails
// closed.
func New(failClosedExit int, decoders map[hooks.Target]hooks.Decoder, responders map[hooks.Target]hooks.Responder) Runner {
	return agentRunner{failClosedExit: failClosedExit, decoders: decoders, responders: responders}.run
}

type agentRunner struct {
	failClosedExit int
	decoders       map[hooks.Target]hooks.Decoder
	responders     map[hooks.Target]hooks.Responder
}

func (r agentRunner) run(ctx context.Context, call Call) int {
	code := r.dispatch(ctx, call)
	// Claude Code and Cursor treat exit 1 as fail-open.
	if code == exitFailure && call.FailClosed {
		return r.failClosedExit
	}
	return code
}

const exitFailure = 1

func (r agentRunner) dispatch(ctx context.Context, call Call) int {
	selected := r.selectHooks(call)
	if len(selected) == 0 {
		// Drain stdin so the agent's write of the payload never meets a closed pipe.
		_, _ = io.Copy(io.Discard, call.Stdin)
		_, _ = fmt.Fprintf(call.Stderr, "wat hook: warning: no handlers for %q\n", call.Event)
		return 0
	}

	raw, err := io.ReadAll(call.Stdin)
	if err != nil {
		_, _ = fmt.Fprintf(call.Stderr, "wat hook: read stdin: %v\n", err)
		return exitFailure
	}
	if len(raw) == 0 {
		_, _ = fmt.Fprintln(call.Stderr, "wat hook: empty stdin")
		return exitFailure
	}
	target := selected[0].Target
	decode, responder := r.decoders[target], r.responders[target]
	if decode == nil || responder.Fold == nil {
		_, _ = fmt.Fprintf(call.Stderr, "wat hook: no decoder or responder for %s %s\n", target.Agent, target.Event)
		return exitFailure
	}
	ev, err := decode(raw)
	if err != nil {
		_, _ = fmt.Fprintf(call.Stderr, "wat hook: decode: %v\n", err)
		return exitFailure
	}

	env, err := envOf(ctx, call, raw)
	if err != nil {
		_, _ = fmt.Fprintf(call.Stderr, "wat hook: work tree: %v\n", err)
		return exitFailure
	}
	acc, code := r.invokeAll(ctx, call, env, selected, responder.Fold, ev)
	if code != 0 {
		return code
	}
	return r.write(call, responder.Encode, acc)
}

func (r agentRunner) selectHooks(call Call) []hooks.Hook {
	var out []hooks.Hook
	for _, h := range call.Hooks {
		if h.Target.Event == call.Event {
			out = append(out, h)
		}
	}
	return out
}

func envOf(ctx context.Context, call Call, raw []byte) (hooks.Env, error) {
	// An agent in a linked worktree reports it as the "cwd", while wat starts in
	// the main checkout.
	env := hooks.Env{Root: call.Root, WorkTree: call.WorkTree}
	if call.WorkTree == nil {
		return env, nil
	}
	// All three agents name it "cwd". The git agent's payload is a commit
	// message, which names none; each decoder reports its own malformed payload.
	var payload struct {
		Cwd string `json:"cwd"`
	}
	if json.Unmarshal(raw, &payload) != nil || payload.Cwd == "" {
		return env, nil
	}
	top, err := call.WorkTree(ctx, payload.Cwd)
	if err != nil {
		return env, err
	}
	if top != "" {
		env.Root = top
	}
	return env, nil
}

func (r agentRunner) invokeAll(ctx context.Context, call Call, env hooks.Env, selected []hooks.Hook, fold func(acc, out any) (any, bool, error), ev any) (any, int) {
	var acc any
	for _, h := range selected {
		out, err := h.Run(ctx, env, ev)
		if err != nil {
			_, _ = fmt.Fprintf(call.Stderr, "wat hook: %v\n", err)
			return nil, exitFailure
		}
		if out == nil {
			continue
		}
		var stop bool
		acc, stop, err = fold(acc, out)
		if err != nil {
			_, _ = fmt.Fprintf(call.Stderr, "wat hook: merge: %v\n", err)
			return nil, exitFailure
		}
		if stop {
			break
		}
	}
	return acc, 0
}

func (r agentRunner) write(call Call, encode func(any) ([]byte, int, error), acc any) int {
	if acc == nil {
		return 0
	}
	body, exit, err := encode(acc)
	if err != nil {
		_, _ = fmt.Fprintf(call.Stderr, "wat hook: encode: %v\n", err)
		return exitFailure
	}
	if _, err := call.Stdout.Write(body); err != nil {
		_, _ = fmt.Fprintf(call.Stderr, "wat hook: write stdout: %v\n", err)
		return exitFailure
	}
	return exit
}
