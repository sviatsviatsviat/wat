package messagedisplay

// Override returns a display-content override result.
func Override(content string) Output {
	return results{}.Override(content)
}
