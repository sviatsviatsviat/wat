package common

import "context"

type unmergeableHook struct{}

func (unmergeableHook) Targets() []Target {
	decode := func([]byte) (Event, error) { return pingEvent{}, nil }
	return []Target{{Agent: testTarget.Agent, Event: pingEventName, Decode: decode}}
}

func (unmergeableHook) Invoke(context.Context, Env, Target, Event) (Output, error) {
	return &unmergeableOutput{}, nil
}
