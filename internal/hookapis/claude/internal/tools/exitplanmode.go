package tools

// ToolExitPlanMode is the exit-plan-mode tool.
const ToolExitPlanMode = "ExitPlanMode"

// ExitPlanModeInput is the input schema for the ExitPlanMode tool.
type ExitPlanModeInput struct {
	Plan         string `json:"plan"`
	PlanFilePath string `json:"plan_file_path,omitempty"`
}
