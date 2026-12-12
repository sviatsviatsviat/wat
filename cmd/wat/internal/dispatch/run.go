package dispatch

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Run invokes the enabled hooks that target req's event, in req.Hooks order,
// and returns the process exit code. Non-empty outputs are merged until one
// reports Stop, then encoded to s.Out, or to s.Err when a common.BodyOnStderr
// asks. With no such hook it returns 0 without decoding. Any failure writes to
// s.Err and returns 1.
func Run(ctx context.Context, req Request, s Streams) int {
	hooks := selectHooks(req)
	if len(hooks) == 0 {
		// Drain stdin so the agent's write of the payload never meets a closed pipe.
		_, _ = io.Copy(io.Discard, s.In)
		_, _ = fmt.Fprintf(s.Err, "wat hook: %s: warning: no handlers for %q\n", req.Agent, req.Event)
		return 0
	}

	raw, err := io.ReadAll(s.In)
	if err != nil {
		_, _ = fmt.Fprintf(s.Err, "wat hook: read stdin: %v\n", err)
		return 1
	}
	if len(raw) == 0 {
		_, _ = fmt.Fprintln(s.Err, "wat hook: empty stdin")
		return 1
	}
	ev, err := hooks[0].target.Decode(raw)
	if err != nil {
		_, _ = fmt.Fprintf(s.Err, "wat hook: %s: decode: %v\n", req.Agent, err)
		return 1
	}

	acc, code := invokeAll(ctx, req.Agent, hooks, ev, s.Err)
	if code != 0 {
		return code
	}
	return write(s, req.Agent, acc)
}

// selected is a hook of an enabled module that targets the requested event.
type selected struct {
	hook   common.Hook
	target common.Target
	env    common.Env
}

// selectHooks returns the hooks of req that target its event, with the Env of the repository.
func selectHooks(req Request) []selected {
	env := repoEnv{root: req.Root}
	var out []selected
	for _, h := range req.Hooks {
		for _, t := range h.Targets() {
			if t.Agent == req.Agent && t.Event == req.Event {
				out = append(out, selected{hook: h, target: t, env: env})
				break
			}
		}
	}
	return out
}

// invokeAll runs the hooks in order and folds their outputs into one. It
// skips the remaining hooks only after an error, which fails the event, or
// once the folded output reports Stop.
func invokeAll(ctx context.Context, agent string, hooks []selected, ev common.Event, errw io.Writer) (common.Output, int) {
	var acc common.Output
	for _, h := range hooks {
		out, err := h.hook.Invoke(ctx, h.env, h.target, ev)
		if err != nil {
			// The hook's error names its module and event (modules.Registry.AddHook).
			_, _ = fmt.Fprintf(errw, "wat hook: %s: %v\n", agent, err)
			return nil, 1
		}
		if out == nil || out.IsZero() {
			continue
		}
		if acc == nil || acc.IsZero() {
			acc = out
		} else {
			merged, warnings, err := acc.Merge(out)
			if err != nil {
				_, _ = fmt.Fprintf(errw, "wat hook: %s: merge: %v\n", agent, err)
				return nil, 1
			}
			for _, w := range warnings {
				_, _ = fmt.Fprintf(errw, "wat hook: %s: merge: %s\n", agent, w)
			}
			acc = merged
		}
		if acc.Stop() {
			break
		}
	}
	return acc, 0
}

func write(s Streams, agent string, acc common.Output) int {
	if acc == nil || acc.IsZero() {
		return 0
	}
	body, exit, err := acc.Encode()
	if err != nil {
		_, _ = fmt.Fprintf(s.Err, "wat hook: %s: encode: %v\n", agent, err)
		return 1
	}
	if len(body) == 0 {
		return exit
	}
	if toStderr, ok := acc.(common.BodyOnStderr); ok && toStderr.BodyOnStderr() {
		if _, err := fmt.Fprintln(s.Err, strings.TrimRight(string(body), "\r\n")); err != nil {
			return 1
		}
		return exit
	}
	if _, err := s.Out.Write(body); err != nil {
		_, _ = fmt.Fprintf(s.Err, "wat hook: write stdout: %v\n", err)
		return 1
	}
	return exit
}
