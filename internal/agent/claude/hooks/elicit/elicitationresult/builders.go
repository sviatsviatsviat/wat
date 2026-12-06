package elicitationresult

// Accept returns an accept action result.
func Accept() Output {
	return results{}.Accept()
}

// Decline returns a decline action result that blocks the response.
func Decline() Output {
	return results{}.Decline()
}

// Cancel returns a cancel action result.
func Cancel() Output {
	return results{}.Cancel()
}
