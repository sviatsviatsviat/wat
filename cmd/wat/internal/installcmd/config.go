package installcmd

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type config struct {
	Root    string
	Hooks   []common.Hook
	Agents  []common.Agent
	WatPath string
}
