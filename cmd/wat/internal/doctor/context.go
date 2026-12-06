package doctor

import "github.com/sviatsviatsviat/wat/cmd/wat/internal/config"

// Context carries the project state that the install checks verify.
type Context struct {
	// WatDir is the .wat/ directory of the project; it is empty when WatErr
	// is set.
	WatDir string
	// WatErr is why no .wat/ directory was found.
	WatErr error
	// Config is the loaded module configuration, whose enabled hooks give
	// the native events that wat install registers. It is nil when WatErr or
	// ConfigErr is set.
	Config *config.Config
	// ConfigErr is set when the module configuration is invalid, so that
	// Config cannot be trusted.
	ConfigErr error
}
