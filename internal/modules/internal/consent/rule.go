package consent

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// RuleOf returns the settings of a guard's module in env, which must be a *S,
// and the rule that compile builds from them. It fails when the settings are
// of another type or compile rejects them, so a guard never runs on a rule
// that quietly matches nothing.
func RuleOf[S, R any](env common.Env, compile func(*S) (*R, error)) (*S, *R, error) {
	s, err := common.SettingsOf[S](env)
	if err != nil {
		return nil, nil, err
	}
	r, err := compile(s)
	if err != nil {
		return nil, nil, err
	}
	return s, r, nil
}
