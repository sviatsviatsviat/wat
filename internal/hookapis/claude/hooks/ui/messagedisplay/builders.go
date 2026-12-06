package messagedisplay

import "github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"

// Override returns a display-content override result.
func Override(content string) Output {
	c := content
	return displayResult{displayContent: &c}.WithCommon(event.Common{})
}
