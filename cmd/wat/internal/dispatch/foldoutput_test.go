package dispatch

import (
	"fmt"
	"sync/atomic"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// foldOutput is an output whose body is overwritten by a later one.
type foldOutput struct {
	body         string
	stop         bool
	encodes      *atomic.Int32
	exitCode     int
	bodyOnStderr bool
}

func (o foldOutput) IsZero() bool { return o.body == "" && !o.stop }

func (o foldOutput) Encode() ([]byte, int, error) {
	if o.encodes != nil {
		o.encodes.Add(1)
	}
	return []byte(o.body), o.exitCode, nil
}

func (o foldOutput) BodyOnStderr() bool { return o.bodyOnStderr }

func (o foldOutput) Merge(other common.Output) (common.Output, []string, error) {
	b, ok := other.(foldOutput)
	if !ok {
		return nil, nil, fmt.Errorf("merge type mismatch: want foldOutput, got %T", other)
	}
	out := o
	var warnings []string
	if o.body != "" && b.body != "" {
		warnings = append(warnings, "body: overwritten by later handler")
	}
	if b.body != "" {
		out.body = b.body
	}
	if b.encodes != nil {
		out.encodes = b.encodes
	}
	out.exitCode = max(out.exitCode, b.exitCode)
	out.stop = o.stop || b.stop
	out.bodyOnStderr = o.bodyOnStderr || b.bodyOnStderr
	return out, warnings, nil
}

func (o foldOutput) Stop() bool { return o.stop }
