package common

import (
	"context"
	"fmt"
	"io"
)

// Runner is an agent's handler for wat hook: it runs the hooks of one native
// event that the agent reports.
type Runner struct {
	// Agent is the agent in --agent flags, Targets and installed commands.
	Agent string
	// FailClosedExit is the exit code that makes the agent deny when wat or a hook
	// fails.
	FailClosedExit int
}

// Run runs the targeting hooks in order and returns the exit code: 0 with a
// warning when there are none, and on failure 1, or FailClosedExit if fail-closed.
func (r Runner) Run(ctx context.Context, call HookCall) int {
	code := r.dispatch(ctx, call)
	// Claude Code and Cursor treat exit 1 as fail-open.
	if code == exitFailure && call.FailClosed {
		return r.FailClosedExit
	}
	return code
}

const exitFailure = 1

func (r Runner) dispatch(ctx context.Context, call HookCall) int {
	hooks := r.selectHooks(call)
	if len(hooks) == 0 {
		// Drain stdin so the agent's write of the payload never meets a closed pipe.
		_, _ = io.Copy(io.Discard, call.Stdin)
		_, _ = fmt.Fprintf(call.Stderr, "wat hook: %s: warning: no handlers for %q\n", r.Agent, call.Event)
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
	ev, err := hooks[0].target.Decode(raw)
	if err != nil {
		_, _ = fmt.Fprintf(call.Stderr, "wat hook: %s: decode: %v\n", r.Agent, err)
		return exitFailure
	}

	acc, code := r.invokeAll(ctx, call, hooks, ev)
	if code != 0 {
		return code
	}
	return r.write(call, acc)
}

func (r Runner) selectHooks(call HookCall) []selectedHook {
	var out []selectedHook
	for _, h := range call.Hooks {
		for _, t := range h.Targets() {
			if t.Agent == r.Agent && t.Event == call.Event {
				out = append(out, selectedHook{hook: h, target: t})
				break
			}
		}
	}
	return out
}

func (r Runner) invokeAll(ctx context.Context, call HookCall, hooks []selectedHook, ev Event) (Output, int) {
	env := repoEnv{root: call.Root}
	var acc Output
	for _, h := range hooks {
		out, err := h.hook.Invoke(ctx, env, h.target, ev)
		if err != nil {
			// The hook's error names its module and event (modules.Registry.AddHook).
			_, _ = fmt.Fprintf(call.Stderr, "wat hook: %s: %v\n", r.Agent, err)
			return nil, exitFailure
		}
		if out == nil || out.IsZero() {
			continue
		}
		if acc == nil || acc.IsZero() {
			acc = out
		} else {
			merged, err := acc.Merge(out)
			if err != nil {
				_, _ = fmt.Fprintf(call.Stderr, "wat hook: %s: merge: %v\n", r.Agent, err)
				return nil, exitFailure
			}
			acc = merged
		}
		if acc.Stop() {
			break
		}
	}
	return acc, 0
}

func (r Runner) write(call HookCall, acc Output) int {
	if acc == nil || acc.IsZero() {
		return 0
	}
	body, exit, err := acc.Encode()
	if err != nil {
		_, _ = fmt.Fprintf(call.Stderr, "wat hook: %s: encode: %v\n", r.Agent, err)
		return exitFailure
	}
	if _, err := call.Stdout.Write(body); err != nil {
		_, _ = fmt.Fprintf(call.Stderr, "wat hook: write stdout: %v\n", err)
		return exitFailure
	}
	return exit
}
