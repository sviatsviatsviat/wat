package config

import (
	"strings"
	"testing"
)

func TestLoad_errors(t *testing.T) {
	for _, tt := range loadErrorsCases {
		t.Run(tt.name, func(t *testing.T) {
			r, _, err := load(t, tt.config)
			if err == nil {
				t.Fatalf("Load = %v, want error", enabled(r))
			}
			got := strings.Split(err.Error(), "\n")
			if len(got) != len(tt.want) {
				t.Fatalf("errors = %q, want %q", got, tt.want)
			}
			for i, want := range tt.want {
				if got[i] != ".wat.json: "+want {
					t.Errorf("error %d = %q, want %q", i+1, got[i], ".wat.json: "+want)
				}
			}
		})
	}
}

type loadErrorsCase struct {
	name   string
	config string
	// want holds each problem, in the order of the error, without the file name prefix.
	want []string
}

// negativeLimit is the error of a negative size limit.
const negativeLimit = "gh.size.limit: must not be negative"

var loadErrorsCases = []loadErrorsCase{
	{
		name:   "every rule that fails in one table is a problem of its own",
		config: `{"gh": {"size": {"limit": -1, "plain": ""}}}`,
		want:   []string{negativeLimit, "gh.size.plain: must not be empty"},
	},
	{
		name:   "a null setting",
		config: `{"gh": {"size": {"names": null}}}`,
		want:   []string{"gh.size.names: must not be null"},
	},
	{
		name:   "unknown module",
		config: `{"nope": {}}`,
		want:   []string{`no module named "nope"`},
	},
	{
		name:   "unknown check",
		config: `{"gh": {"typo": {"enabled": true}}}`,
		want:   []string{`module "gh" has no check "typo" (checks: pr-title, labels, size)`},
	},
	{
		name:   "unknown check in a module without any",
		config: `{"bare": {"typo": {}}}`,
		want:   []string{`module "bare" has no check "typo" (checks: none)`},
	},
	{
		name:   "enabled spelled with a capital in a module",
		config: `{"gh": {"Enabled": false}}`,
		want:   []string{`module "gh" has no check "Enabled" (checks: pr-title, labels, size)`},
	},
	{
		name:   "enabled spelled with a capital in a check",
		config: `{"gh": {"labels": {"Enabled": true}}}`,
		want:   []string{"unknown key gh.labels.Enabled"},
	},
	{
		name:   "enabled of a module has the wrong type",
		config: `{"gh": {"enabled": "yes"}}`,
		want:   []string{"gh.enabled: want a boolean, got a string"},
	},
	{
		name:   "enabled of a check has the wrong type",
		config: `{"gh": {"labels": {"enabled": 1}}}`,
		want:   []string{"gh.labels.enabled: want a boolean, got a number"},
	},
	{
		name:   "a module that is not an object",
		config: `{"gh": []}`,
		want:   []string{"gh: want an object, got an array"},
	},
	{
		name:   "a null module",
		config: `{"gh": null}`,
		want:   []string{"gh: want an object, got null"},
	},
	{
		name:   "a check that is not an object",
		config: `{"gh": {"labels": true}}`,
		want:   []string{"gh.labels: want an object, got a boolean"},
	},
	{
		name:   "hooks that are not an object",
		config: `{"docs": {"hooks": "x"}}`,
		want:   []string{"docs.hooks: want an object, got a string"},
	},
	{
		name:   "hooks of a module that binds none",
		config: `{"gh": {"hooks": {}}}`,
		want:   []string{"unknown key gh.hooks"},
	},
	{
		name:   "option keys on a check without options",
		config: `{"gh": {"labels": {"limit": 2}}}`,
		want:   []string{"unknown key gh.labels.limit"},
	},
	{
		name:   "an option misspelled in case",
		config: `{"gh": {"size": {"Limit": 2}}}`,
		want:   []string{"unknown key gh.size.Limit"},
	},
	{
		name:   "an option of the wrong type",
		config: `{"gh": {"size": {"limit": "big"}}}`,
		want:   []string{"gh.size.limit: want an integer, got a string"},
	},
	{
		name:   "an option rejected by its check",
		config: `{"gh": {"size": {"limit": -1}}}`,
		want:   []string{negativeLimit},
	},
	{
		name:   "a disabled check's invalid option is still reported",
		config: `{"gh": {"size": {"enabled": false, "limit": -1}}}`,
		want:   []string{negativeLimit},
	},
	{
		name:   "a disabled module's invalid option is still reported",
		config: `{"gh": {"enabled": false, "size": {"limit": -1}}}`,
		want:   []string{negativeLimit},
	},
	{
		name:   "a hook setting rejected by the module",
		config: `{"docs": {"hooks": {"base": ""}}}`,
		want:   []string{"docs.hooks.base: must not be empty"},
	},
	{
		name:   "an element of the hook settings",
		config: `{"docs": {"hooks": {"entries": [{"glob": "a"}, {}]}}}`,
		want:   []string{"docs.hooks.entries[2].glob: must not be empty"},
	},
	{
		name:   "an unknown key in an element counts from 1",
		config: `{"docs": {"hooks": {"entries": [{"glob": "a"}, {"glbo": "b"}]}}}`,
		want:   []string{"unknown key docs.hooks.entries[2].glbo"},
	},
	{
		name:   "a wrong type in an element",
		config: `{"docs": {"hooks": {"entries": [{"glob": 1}]}}}`,
		want:   []string{"docs.hooks.entries[1].glob: want a string, got a number"},
	},
	{
		name:   "a table reports one decode problem at a time",
		config: `{"gh": {"size": {"limit": "x", "typo": 1}}}`,
		want:   []string{"gh.size.limit: want an integer, got a string"},
	},
	{
		name:   "separate tables are all reported, sorted",
		config: `{"gh": {"size": {"limit": -1}, "typo": {}}, "docs": {"hooks": {"base": ""}}, "nope": {}}`,
		want: []string{
			"docs.hooks.base: must not be empty",
			`gh.size.limit: must not be negative`,
			`module "gh" has no check "typo" (checks: pr-title, labels, size)`,
			`no module named "nope"`,
		},
	},
}
