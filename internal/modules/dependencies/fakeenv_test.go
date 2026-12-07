package dependencies

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
)

// fakeEnv is a common.Env with a root and the given settings. The guard calls
// no other method, so the embedded Env stays nil.
type fakeEnv struct {
	common.Env
	settings any
}

func (fakeEnv) Root() string { return consenttest.Abs(repoRoot) }

func (e fakeEnv) Settings() any { return e.settings }
