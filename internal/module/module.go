package module

import (
	"context"
	"fmt"
	"regexp"
)

// Module is a unit of repository policy compiled into wat. A repository
// enables it by committing .wat/<Name>.toml.
type Module struct {
	// Name is the module's identifier: the stem of its config file, the
	// prefix of its findings and the first part of a "module/check" argument
	// to wat check. It must satisfy ValidName and be unique among modules.
	Name string
	// Summary is a one-line description of what the module is for.
	Summary string
	// Checks are the module's checks, in the order wat check runs them. The
	// zero value is a module without checks.
	Checks []Check
	// Hooks are the module's hooks, in the order wat hook invokes them for
	// an event that several of them handle, and the events wat install
	// registers for an enabled module are the Targets of its enabled hooks.
	// The zero value is a module without hooks.
	Hooks []Hook
}

// Check is one verification of a repository, run by wat check in CI and
// locally.
type Check struct {
	// Name identifies the check within its module and is the key of its
	// [checks.<Name>] table in the module's config. It must satisfy ValidName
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

var validName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// ValidName reports whether name can name a module or a check: lower-case
// letters and digits in groups separated by single hyphens. The restriction
// keeps names safe as file stems, bare TOML keys and "module/check"
// arguments.
func ValidName(name string) bool {
	return validName.MatchString(name)
}

// Validate reports why mods is not a usable module list: a module, check or
// hook with an invalid or repeated name, a check without a Run function, or a
// hook that targets no native event. It returns nil for an empty list.
func Validate(mods []Module) error {
	modules := make(map[string]bool, len(mods))
	for _, m := range mods {
		if !ValidName(m.Name) {
			return fmt.Errorf("module name %q is invalid: use lower-case letters, digits and single hyphens", m.Name)
		}
		if modules[m.Name] {
			return fmt.Errorf("module %q is defined more than once", m.Name)
		}
		modules[m.Name] = true

		checks := make(map[string]bool, len(m.Checks))
		for _, c := range m.Checks {
			if !ValidName(c.Name) {
				return fmt.Errorf("module %q: check name %q is invalid: use lower-case letters, digits and single hyphens", m.Name, c.Name)
			}
			if checks[c.Name] {
				return fmt.Errorf("module %q: check %q is defined more than once", m.Name, c.Name)
			}
			checks[c.Name] = true
			if c.Run == nil {
				return fmt.Errorf("module %q: check %q has no Run function", m.Name, c.Name)
			}
		}

		hooks := make(map[string]bool, len(m.Hooks))
		for _, h := range m.Hooks {
			name := h.HookName()
			if !ValidName(name) {
				return fmt.Errorf("module %q: hook name %q is invalid: use lower-case letters, digits and single hyphens", m.Name, name)
			}
			if hooks[name] {
				return fmt.Errorf("module %q: hook %q is defined more than once", m.Name, name)
			}
			hooks[name] = true
			if len(h.Targets()) == 0 {
				return fmt.Errorf("module %q: hook %q targets no native event", m.Name, name)
			}
		}
	}
	return nil
}
