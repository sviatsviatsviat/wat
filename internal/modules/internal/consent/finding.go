package consent

// Finding is one objection of a guard to the changes.
type Finding struct {
	// Text is the line the follow-up reports.
	Text string
	// Key identifies the finding in the state file and holds no newline. A
	// new key is reported again, even with the same text.
	Key string
}
