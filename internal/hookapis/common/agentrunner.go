package common

import (
	"context"
	"fmt"
	"io"
)

type agentRunner struct {
	adapter        PortableAdapter
	failClosedExit int
}

func (r agentRunner) run(ctx context.Context, call HookCall) int {
	code := r.dispatch(ctx, call)
	// Claude Code and Cursor treat exit 1 as fail-open.
	if code == exitFailure && call.FailClosed {
		return r.failClosedExit
	}
	return code
}

const exitFailure = 1

func (r agentRunner) dispatch(ctx context.Context, call HookCall) int {
	hooks := r.selectHooks(call)
	if len(hooks) == 0 {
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
	ev, err := hooks[0].target.Decode(raw)
	if err != nil {
		_, _ = fmt.Fprintf(call.Stderr, "wat hook: decode: %v\n", err)
		return exitFailure
	}

	acc, code := r.invokeAll(ctx, call, hooks, ev)
	if code != 0 {
		return code
	}
	return r.write(call, acc)
}

func (r agentRunner) selectHooks(call HookCall) []selectedHook {
	var out []selectedHook
	for _, h := range call.Hooks {
		native, ok := adapt(r.adapter, h)
		if !ok {
			continue
		}
		for _, t := range native.Targets() {
			if t.Event == call.Event {
				out = append(out, selectedHook{hook: native, target: t})
				break
			}
		}
	}
	return out
}

func (r agentRunner) invokeAll(ctx context.Context, call HookCall, hooks []selectedHook, ev Event) (Output, int) {
	env := repoEnv{root: call.Root}
	var acc Output
	for _, h := range hooks {
		out, err := h.hook.Invoke(ctx, env, h.target, ev)
		if err != nil {
			// The hook's error names its module and event (ModuleHook).
			_, _ = fmt.Fprintf(call.Stderr, "wat hook: %v\n", err)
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
				_, _ = fmt.Fprintf(call.Stderr, "wat hook: merge: %v\n", err)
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

func (r agentRunner) write(call HookCall, acc Output) int {
	if acc == nil || acc.IsZero() {
		return 0
	}
	body, exit, err := acc.Encode()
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
