package doctorcmd

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type warningConfig struct{ common.FlatHookConfig }

func (warningConfig) Warnings(common.JSONObject) []common.ConfigWarning {
	return []common.ConfigWarning{{Message: "delta hooks are off", Fix: "turn them on"}}
}
