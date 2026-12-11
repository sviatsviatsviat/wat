package config

// Deps holds the file system functions Read uses.
type Deps struct {
	// ReadFile reads a file, as os.ReadFile does.
	ReadFile func(string) ([]byte, error)
}
