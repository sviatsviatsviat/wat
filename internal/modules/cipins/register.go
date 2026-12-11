package cipins

import "github.com/sviatsviatsviat/wat/internal/modules"

// Register adds the module's check, which is enabled by default, to r.
func Register(r *modules.Registry) {
	r.PlainCheck("ci-pins", true, "actions", "Every action a GitHub Actions workflow uses is pinned to an exact @vN.N.N tag.", checkActions)
}
