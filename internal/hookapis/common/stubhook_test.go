package common

import "context"

type stubHook struct{ targets []Target }

func (h stubHook) Targets() []Target { return h.targets }

func (stubHook) Invoke(context.Context, Env, Target, Event) (Output, error) {
	return nil, nil
}
