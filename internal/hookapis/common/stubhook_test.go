package common

import "context"

// stubHook is a Hook with fixed targets.
type stubHook struct{ targets []Target }

func (h stubHook) Targets() []Target { return h.targets }

func (stubHook) Invoke(context.Context, Env, Target, Event) (Output, error) {
	return nil, nil
}
