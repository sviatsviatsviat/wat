package tools

// Canonical update_todo / TodoWrite tool names accepted by [Input.AsUpdateTodo].
const (
	ToolUpdateTodo      = "update_todo"
	ToolTodoWriteClaude = "TodoWrite"
)

// UpdateTodoInput is the input schema for update_todo / TodoWrite.
// Fields follow the Claude TodoWrite shape (todos with content, status, activeForm).
type UpdateTodoInput struct {
	Todos []TodoItem `json:"todos"`
}

// TodoItem is one entry in UpdateTodoInput.
type TodoItem struct {
	Content    string `json:"content"`
	Status     string `json:"status"`
	ActiveForm string `json:"activeForm,omitempty"`
}
