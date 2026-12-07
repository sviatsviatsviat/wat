package workspaceopen

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Output is the response for workspaceOpen events.
// Construct via the builders in this package and With* methods. A nil value is a no-op.
type Output interface {
	common.Output
	isOutput()
	// WithPluginPaths sets absolute plugin directories to load for the workspace.
	WithPluginPaths(paths []string) Output
}

type output struct {
	common.ResponseState[output, workspaceFields]
}

func (output) isOutput() {}

// IsZero reports whether this hook response is empty.
func (o output) IsZero() bool {
	return len(o.Fields.pluginPaths) == 0
}

// WithPluginPaths sets absolute plugin directories to load for the workspace.
func (o output) WithPluginPaths(paths []string) Output {
	o.Fields.pluginPaths = append([]string(nil), paths...)
	return o
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return false
}
