package messagedisplay

// Override returns a display-content override result.
func Override(content string) Output {
	c := content
	return output{displayContent: &c}
}
