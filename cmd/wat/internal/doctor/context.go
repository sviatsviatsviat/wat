package doctor

import "github.com/sviatsviatsviat/wat/internal/run"

// Context carries the project state that the install checks verify.
type Context struct {
	// WatDir is the .wat/ directory of the project; it is empty when WatErr
	// is set.
	WatDir string
	// WatErr is why no .wat/ directory was found.
	WatErr error
	// Manifest holds the native events that the enabled modules register.
	Manifest run.Manifest
	// ManifestErr is set when the module configuration is invalid, so that
	// Manifest cannot be trusted.
	ManifestErr error
}
