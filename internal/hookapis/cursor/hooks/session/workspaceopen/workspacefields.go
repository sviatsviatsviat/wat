package workspaceopen

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type workspaceFields struct {
	pluginPaths []string
}

func (f workspaceFields) response() output {
	return output{common.ResponseState[output, workspaceFields]{Fields: f}}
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
