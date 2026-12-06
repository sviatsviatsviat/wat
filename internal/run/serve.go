package run

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Serve merges hooks into a local dialect router (same dialect name appends
// handlers), runs one hook dispatch cycle on os.Stdin / os.Stdout / os.Stderr,
// then os.Exit with the resulting code.
//
// Optional --agent and --event flags in os.Args force dialect and event
// selection (skipping payload detect/peek). When a hint disagrees with the
// payload, Serve warns on stderr and continues with the hint.
func Serve(hooks ...Hooks) {
	r := newRouter()
	contribute(r, hooks)
	code := serve(context.Background(), r, os.Stdin, os.Stdout, os.Stderr, parseServeHints(os.Args[1:]))
	os.Exit(code)
}

// Dispatch merges hooks into a local dialect router, runs one hook dispatch
// cycle for the native event named event of agent, and returns the process
// exit code instead of exiting. It reads the payload from in, writes the
// encoded response to out and diagnostics to errw.
//
// agent is a dialect name ("claude", "copilot" or "cursor") and event a native
// event name such as "PreToolUse"; both are required, and an empty one is a
// usage error that exits 1. They select the dialect and event; Dispatch still
// detects the payload's dialect and peeks its hook_event_name, but only to
// warn on errw when they disagree with the arguments, which still win. When no hooks register the agent, or
// none handle the event, Dispatch warns on errw and returns 0 without decoding
// the payload. Nil hooks are skipped.
func Dispatch(ctx context.Context, agent, event string, in io.Reader, out, errw io.Writer, hooks ...Hooks) int {
	if agent == "" || event == "" {
		_, _ = fmt.Fprintln(errw, "run: agent and event are required")
		return 1
	}
	r := newRouter()
	contribute(r, hooks)
	if _, ok := r.lookup(agent); !ok {
		// Drain stdin so the host's write of the payload never meets a closed pipe.
		_, _ = io.Copy(io.Discard, in)
		_, _ = fmt.Fprintf(errw, "run: %s: warning: no handlers for %q\n", agent, event)
		return 0
	}
	return serve(ctx, r, in, out, errw, serveHints{agent: agent, event: event})
}

func contribute(r Registry, hooks []Hooks) {
	for _, h := range hooks {
		if h == nil {
			continue
		}
		h.Contribute(r)
	}
}

func serve(ctx context.Context, router *router, in io.Reader, out io.Writer, errw io.Writer, hints serveHints) int {
	raw, code := readStdin(in, errw)
	if code != 0 {
		return code
	}

	name, d, code := resolveDialect(router, raw, hints, errw)
	if code != 0 {
		return code
	}

	eventName, code := resolveEvent(d, name, raw, hints, errw)
	if code != 0 {
		return code
	}

	handlers := d.HandlersFor(eventName)
	if len(handlers) == 0 {
		_, _ = fmt.Fprintf(errw, "run: %s: warning: no handlers for %q\n", name, eventName)
		return 0
	}

	event, err := d.Codec().DecodeAs(raw, eventName)
	if err != nil {
		_, _ = fmt.Fprintf(errw, "run: %s: decode: %v\n", name, err)
		return 1
	}

	acc, code := invokeHandlers(ctx, name, handlers, event, errw)
	if code != 0 {
		return code
	}
	return writeOutput(out, errw, name, acc)
}

func readStdin(in io.Reader, errw io.Writer) (raw []byte, code int) {
	raw, err := io.ReadAll(in)
	if err != nil {
		_, _ = fmt.Fprintf(errw, "run: read stdin: %v\n", err)
		return nil, 1
	}
	if len(raw) == 0 {
		_, _ = fmt.Fprintln(errw, "run: empty stdin")
		return nil, 1
	}
	return raw, 0
}

func invokeHandlers(ctx context.Context, dialectName string, handlers []hookkit.HookHandler, event hookkit.Event, errw io.Writer) (hookkit.Output, int) {
	var acc hookkit.Output
	for _, h := range handlers {
		outVal, err := h.Invoke(ctx, event)
		if err != nil {
			_, _ = fmt.Fprintf(errw, "run: %s: handler: %v\n", dialectName, err)
			return nil, 1
		}
		if outVal == nil || outVal.IsZero() {
			continue
		}
		if acc == nil || acc.IsZero() {
			acc = outVal
		} else {
			merged, warnings, err := acc.Merge(outVal)
			if err != nil {
				_, _ = fmt.Fprintf(errw, "run: %s: merge: %v\n", dialectName, err)
				return nil, 1
			}
			for _, w := range warnings {
				_, _ = fmt.Fprintf(errw, "run: %s: merge: %s\n", dialectName, w)
			}
			acc = merged
		}
		if acc.Stop() {
			break
		}
	}
	return acc, 0
}

func writeOutput(out, errw io.Writer, dialectName string, acc hookkit.Output) int {
	if acc == nil || acc.IsZero() {
		return 0
	}
	body, exitCode, err := acc.Encode()
	if err != nil {
		_, _ = fmt.Fprintf(errw, "run: %s: encode: %v\n", dialectName, err)
		return 1
	}
	if len(body) == 0 {
		return exitCode
	}
	if toStderr, ok := acc.(hookkit.BodyOnStderr); ok && toStderr.BodyOnStderr() {
		if _, err := fmt.Fprintln(errw, strings.TrimRight(string(body), "\r\n")); err != nil {
			return 1
		}
		return exitCode
	}
	if _, err := out.Write(body); err != nil {
		_, _ = fmt.Fprintf(errw, "run: write stdout: %v\n", err)
		return 1
	}
	return exitCode
}
