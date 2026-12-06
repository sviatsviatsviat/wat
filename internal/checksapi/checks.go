package checksapi

import "context"

// Check is one verification of a repository, run by wat check in CI and
// locally.
type Check struct {
	// Name identifies the check within its module and is the key of its
	// [checks.<Name>] table in the module's config. It must satisfy modules.ValidName
	// and be unique within the module.
	Name string
	// Summary is a one-line description of what the check verifies.
	Summary string
	// Run verifies the repository. It reports each violation with
	// Repo.Fail and returns nil, even when it found violations. A non-nil
	// error means the check could not be performed, for example an
	// unreadable file; wat check treats it differently from a finding.
	// Run must be non-nil.
	Run func(ctx context.Context, repo *Repo) error
}

// Finding is one violation reported by a check.
type Finding struct {
	// Module is the name of the module that owns the check.
	Module string
	// Check is the name of the check that reported the finding.
	Check string
	// Where locates the violation, usually a repository-relative path with an
	// optional line, such as "docs/a.md:3". Empty when the violation has no
	// location.
	Where string
	// Message says what is wrong.
	Message string
}

// Repo is the repository a check inspects and the sink for its findings. A
// Repo belongs to one check run and is not safe for concurrent use.
type Repo struct {
	// Root is the absolute path of the directory that contains .wat/.
	Root string

	module   string
	check    string
	findings []Finding
}

// NewRepo returns the Repo for one run of the named check of the named
// module against the repository at root.
func NewRepo(root, moduleName, checkName string) *Repo {
	return &Repo{Root: root, module: moduleName, check: checkName}
}

// Fail records a violation of the check that owns r. where locates it and may
// be empty; message says what is wrong.
func (r *Repo) Fail(where, message string) {
	r.findings = append(r.findings, Finding{Module: r.module, Check: r.check, Where: where, Message: message})
}

// Findings returns the violations recorded by Fail, in the order they were
// recorded. The result is a copy; it is nil when none were recorded.
func (r *Repo) Findings() []Finding {
	return append([]Finding(nil), r.findings...)
}
