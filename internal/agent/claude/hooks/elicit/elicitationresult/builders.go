package elicitationresult

// Accept returns an accept action result.
func Accept() Output {
	return output{action: "accept"}
}

// Decline returns a decline action result that blocks the response.
func Decline() Output {
	return output{action: "decline"}
}

// Cancel returns a cancel action result.
func Cancel() Output {
	return output{action: "cancel"}
}
