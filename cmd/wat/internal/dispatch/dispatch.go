package dispatch

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Request identifies one hook invocation.
type Request struct {
	// Root is the absolute path of the directory that contains .wat/. Hooks
	// see it as Env.Root.
	Root string
	// Config is the loaded configuration. Only the enabled hooks of its
	// enabled modules run.
	Config *config.Config
	// Agent is the canonical agent dialect name ("claude", "copilot" or
	// "cursor") that sent the event.
	Agent string
	// Event is the native event name as the agent writes it, for example
	// "PreToolUse".
	Event string
}

// Streams holds the process streams of one invocation.
type Streams struct {
	// In carries the agent's event payload.
	In io.Reader
	// Out receives the response to the agent.
	Out io.Writer
	// Err receives diagnostics and any response the agent reads from stderr.
	Err io.Writer
}

// selected is a hook of an enabled module that targets the requested event.
type selected struct {
	module string
	hook   common.Hook
	target common.Target
	env    common.Env
}

// Run invokes the enabled hooks whose targets include the Agent and Event of
// req, in module order and then hook order, and returns the process exit code.
//
// When no enabled hook targets the event, Run drains the payload, warns on
// s.Err and returns 0 without decoding. Otherwise it reads the payload, which
// must not be empty, decodes it once with the Decode of the first selected
// hook's target, and invokes each hook with the Env of its module. A hook's
// nil or zero output is skipped; every other output is merged into the ones
// before it, with the merge warnings on s.Err, and no later hook runs once the
// merged output reports Stop. The merged output is encoded once: its body goes
// to s.Out, or to s.Err when the output is a common.BodyOnStderr that asks for
// it, and Run returns its exit code. A read, decode, hook, merge or encode
// failure writes a diagnostic to s.Err and returns 1, which hookcmd maps to
// the agent's fail-closed code when asked.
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

// selectHooks returns the enabled hooks of req.Config that target the event of
// req, with the Env of their module.
func selectHooks(req Request) []selected {
	if req.Config == nil {
		return nil
	}
	var out []selected
	for _, m := range req.Config.Modules {
		env := moduleEnv{root: req.Root, module: m.Module.Name, checks: m.Checks, settings: m.Settings}
		for _, h := range m.Module.Hooks {
			for _, t := range h.Targets() {
				if t.Agent == req.Agent && t.Event == req.Event {
					out = append(out, selected{module: m.Module.Name, hook: h, target: t, env: env})
					break
				}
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
			_, _ = fmt.Fprintf(errw, "wat hook: %s: module %s: %s: %v\n", agent, h.module, h.target.Event, err)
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
