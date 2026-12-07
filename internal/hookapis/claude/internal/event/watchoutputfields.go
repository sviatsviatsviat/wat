package event

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type watchOutputFields[E common.Event] struct {
	watchPaths []string
	env        map[string]string
	writeEnv   func(map[string]string) error
}

func (f watchOutputFields[E]) encodeInto(_, hso map[string]any) {
	if f.watchPaths != nil {
		hso["watchPaths"] = f.watchPaths
	}
}

// EncodeCommon renders this output as Claude Code stdout JSON.
// WithEnv appends export lines to CLAUDE_ENV_FILE when that env var is set.
func (f watchOutputFields[E]) EncodeCommon(common Common) ([]byte, int, error) {
	var native E
	return MarshalEnvOutput(native.EventName(), common, f.encodeInto, f.env, f.writeEnv)
}

// WithCommon rebuilds the response with replacement common fields.
func (f watchOutputFields[E]) WithCommon(common Common) WatchOutput[E] {
	return NewResponse[watchOutput[E]](common, f)
}

// MergeFields folds the response fields for this event.
func (f watchOutputFields[E]) MergeFields(b watchOutputFields[E], mergedCommon Common, warnings []string) (common.Output, []string, error) {
	watchPaths, env, warnings := MergeWatchFields(f.watchPaths, b.watchPaths, f.env, b.env, warnings)
	merged := watchOutputFields[E]{
		watchPaths: watchPaths,
		env:        env,
		writeEnv:   f.writeEnv,
	}
	return merged.WithCommon(mergedCommon), warnings, nil
}
