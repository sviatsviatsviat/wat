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

type workspaceFields struct {
	pluginPaths []string
}

func (f workspaceFields) response() output {
	return output{common.ResponseState[output, workspaceFields]{Fields: f}}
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

// EncodeFields renders this output as Cursor stdout JSON.
func (f workspaceFields) EncodeFields() ([]byte, int, error) {
	if len(f.pluginPaths) == 0 {
		return nil, 0, nil
	}
	out := map[string]any{"pluginPaths": f.pluginPaths}
	return common.EncodeJSON(out, 0)
}

// MergeFields folds the response fields for this event.
func (f workspaceFields) MergeFields(b workspaceFields) (common.Output, []string, error) {
	var warnings []string
	pluginPaths, w := common.TakeLastSlice("pluginPaths", f.pluginPaths, b.pluginPaths)
	if w != "" {
		warnings = append(warnings, w)
	}
	return workspaceFields{pluginPaths: pluginPaths}.response(), warnings, nil
}

// Stop reports whether remaining handlers should be skipped.
func (o output) Stop() bool {
	return false
}
