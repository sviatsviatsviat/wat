package doctorcmd

type status int

type result struct {
	group   string
	status  status
	message string
	fix     string
}
