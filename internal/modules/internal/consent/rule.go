package consent

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// RuleOf returns the settings of a guard's module in env, which must be a *S,
// and the rule that compile builds from them. It fails when the settings are
// of another type or compile rejects them, so a guard never runs on a rule
// that quietly matches nothing.
func RuleOf[S, R any](env common.Env, compile func(*S) (*R, error)) (*S, *R, error) {
	s, ok := env.Settings().(*S)
	if !ok {
		return nil, nil, fmt.Errorf("settings are %T, want %T", env.Settings(), s)
	}
	r, err := compile(s)
	if err != nil {
		return nil, nil, err
	}
	return s, r, nil
}
