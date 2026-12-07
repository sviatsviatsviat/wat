package setting_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/setting"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

const (
	keyMax       = "max"
	keyName      = "name"
	keyMode      = "mode"
	keyGlob      = "glob"
	keyEntries   = "entries"
	keyGlobs     = "globs"
	keyAfter     = "after"
	pathHooks    = "hooks"
	compareLines = "lines"
	changed      = "changed"
	anArray      = "an array"
)

// entry is an element of the array of tables of sample.
type entry struct {
	Glob    string
	Compare string
	Keys    []string
}

func bindEntry(b *setting.Binder, e *entry) {
	b.String(keyGlob, &e.Glob, "", "", setting.NotEmpty)
	b.String("compare", &e.Compare, "", "")
	b.Strings("keys", &e.Keys, nil, "")
	b.Check(func() error {
		if e.Glob == "x" && len(e.Keys) > 0 {
			return errors.New("x takes no keys")
		}
		return nil
	})
}

// sample binds every kind of key, with an array of tables declared before the
// last scalar to show that a Doc writes it last.
type sample struct {
	Max     int64
	On      bool
	Name    string
	Mode    string
	Globs   []string
	Entries []entry
	After   string
}

func (s *sample) Bind(b *setting.Binder) {
	b.Int(keyMax, &s.Max, 5, "The limit.", setting.AtLeast(1))
	b.Bool("on", &s.On, true, "Whether it is on.")
	b.String(keyName, &s.Name, "n", "A name.", setting.NotEmpty)
	b.Enum(keyMode, &s.Mode, "a", "The mode.", "a", "b", "c")
	b.Strings(keyGlobs, &s.Globs, []string{"g"}, "The globs.", func(g string) error {
		if strings.HasPrefix(g, "!") {
			return errors.New("bad glob " + g)
		}
		return nil
	})
	setting.Tables(b, keyEntries, &s.Entries, []entry{{Glob: "d", Compare: compareLines}}, "The entries.", bindEntry)
	b.String(keyAfter, &s.After, "z", "Declared after the array of tables.")
}

func wantDefaults() sample {
	return sample{Max: 5, On: true, Name: "n", Mode: "a", Globs: []string{"g"}, Entries: []entry{{Glob: "d", Compare: compareLines}}, After: "z"}
}

func TestNew_setsDefaults(t *testing.T) {
	got := setting.New[sample]()
	if want := wantDefaults(); !reflect.DeepEqual(*got, want) {
		t.Errorf("New = %+v, want %+v", *got, want)
	}
}

func TestDefaults_replacesAndDoesNotShare(t *testing.T) {
	s := sample{Max: 9, Globs: []string{"other"}}
	setting.Defaults(&s)
	if want := wantDefaults(); !reflect.DeepEqual(s, want) {
		t.Errorf("Defaults = %+v, want %+v", s, want)
	}
	s.Globs[0] = changed
	if again := setting.New[sample](); again.Globs[0] != "g" {
		t.Errorf("a default slice is shared: %v", again.Globs)
	}
}

var readCases = []struct {
	name  string
	path  string
	table setting.Table
	want  sample
	errs  []string
}{
	{name: "a nil table yields the defaults", want: wantDefaults()},
	{name: "an empty table yields the defaults", table: setting.Table{}, want: wantDefaults()},
	{
		name: "every key set, as a TOML decoder yields them",
		table: setting.Table{
			keyMax: int64(7), "on": false, keyName: "m", keyMode: "c", keyAfter: "q",
			keyGlobs:   []any{"a", "b"},
			keyEntries: []map[string]any{{keyGlob: "p", "keys": []any{"k"}}, {keyGlob: "q", "compare": "quoted"}},
		},
		want: sample{Max: 7, Name: "m", Mode: "c", After: "q", Globs: []string{"a", "b"}, Entries: []entry{{Glob: "p", Keys: []string{"k"}}, {Glob: "q", Compare: "quoted"}}},
	},
	{
		name:  "an inline array of tables is an array of any",
		table: setting.Table{keyEntries: []any{map[string]any{keyGlob: "p"}}},
		want:  func() sample { s := wantDefaults(); s.Entries = []entry{{Glob: "p"}}; return s }(),
	},
	{
		name:  "an empty array of tables replaces the default",
		table: setting.Table{keyEntries: []any{}},
		want:  func() sample { s := wantDefaults(); s.Entries = []entry{}; return s }(),
	},
	{
		name:  "an unknown key names its full path",
		path:  "checks.size",
		table: setting.Table{"mox": int64(1)},
		want:  wantDefaults(),
		errs:  []string{"unknown key checks.size.mox"},
	},
	{
		name:  "an unknown key at the root has no prefix",
		table: setting.Table{"mox": int64(1), "aaa": "x"},
		want:  wantDefaults(),
		errs:  []string{"unknown key aaa", "unknown key mox"},
	},
	{
		name:  "an unknown key inside an element names its element",
		path:  pathHooks,
		table: setting.Table{keyEntries: []map[string]any{{keyGlob: "p"}, {keyGlob: "q", "glbo": "x"}}},
		want:  func() sample { s := wantDefaults(); s.Entries = []entry{{Glob: "p"}, {Glob: "q"}}; return s }(),
		errs:  []string{"unknown key hooks.entries[2].glbo"},
	},
	{
		name:  "wrong types name the key and what was found",
		path:  pathHooks,
		table: setting.Table{keyMax: "7", "on": int64(1), keyName: true, keyGlobs: []any{"a", int64(1)}, keyEntries: "x"},
		want:  wantDefaults(),
		errs: []string{
			"hooks.entries: want an array of tables, got a string",
			"hooks.globs: want an array of strings, got an array",
			"hooks.max: want an integer, got a string",
			"hooks.name: want a string, got a boolean",
			"hooks.on: want a boolean, got an integer",
		},
	},
	{
		name:  "a table where a value belongs is a wrong type",
		table: setting.Table{keyMax: map[string]any{"a": int64(1)}, keyMode: 1.5},
		want:  wantDefaults(),
		errs:  []string{"max: want an integer, got a table", "mode: want a string, got a float"},
	},
	{
		name:  "an element that is not a table is a wrong type",
		table: setting.Table{keyEntries: []any{"x"}},
		want:  wantDefaults(),
		errs:  []string{"entries: want an array of tables, got an array"},
	},
	{
		name:  "failed checks name the key",
		path:  pathHooks,
		table: setting.Table{keyMax: int64(0), keyName: "", keyMode: "z", keyGlobs: []any{"!a", "ok", "!b"}},
		want:  sample{Max: 0, Name: "", Mode: "z", Globs: []string{"!a", "ok", "!b"}, On: true, Entries: wantDefaults().Entries, After: "z"},
		errs: []string{
			`hooks.globs: bad glob !a`,
			`hooks.globs: bad glob !b`,
			`hooks.max: must be at least 1`,
			`hooks.mode: must be "a", "b" or "c", not "z"`,
			`hooks.name: must not be empty`,
		},
	},
	{
		name:  "a missing key is checked at its default, so a required key has no valid default",
		path:  pathHooks,
		table: setting.Table{keyEntries: []any{map[string]any{}}},
		want:  func() sample { s := wantDefaults(); s.Entries = []entry{{}}; return s }(),
		errs:  []string{"hooks.entries[1].glob: must not be empty"},
	},
	{
		name:  "a rule of an element names the element and runs on its own keys",
		path:  pathHooks,
		table: setting.Table{keyEntries: []any{map[string]any{keyGlob: "x", "keys": []any{"k"}}, map[string]any{keyGlob: ""}}},
		want: func() sample {
			s := wantDefaults()
			s.Entries = []entry{{Glob: "x", Keys: []string{"k"}}, {}}
			return s
		}(),
		errs: []string{"hooks.entries[1]: x takes no keys", "hooks.entries[2].glob: must not be empty"},
	},
}

func TestRead(t *testing.T) {
	for _, tt := range readCases {
		t.Run(tt.name, func(t *testing.T) {
			var got sample
			errs := setting.Read(&got, tt.path, tt.table)
			var msgs []string
			for _, err := range errs {
				msgs = append(msgs, err.Error())
			}
			slices.Sort(msgs)
			if !reflect.DeepEqual(msgs, tt.errs) {
				t.Errorf("errors = %q, want %q", msgs, tt.errs)
			}
			if len(tt.errs) == 0 && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Read = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestRead_doesNotModifyTheTable(t *testing.T) {
	table := setting.Table{keyGlobs: []any{"a"}, keyEntries: []map[string]any{{keyGlob: "p"}}}
	var s sample
	setting.Read(&s, "", table)
	s.Globs[0], s.Entries[0].Glob = changed, changed
	want := setting.Table{keyGlobs: []any{"a"}, keyEntries: []map[string]any{{keyGlob: "p"}}}
	if !reflect.DeepEqual(table, want) {
		t.Errorf("table = %v, want %v", table, want)
	}
}

func TestWrite(t *testing.T) {
	tests := []struct {
		name string
		edit func(*sample)
		want setting.Doc
	}{
		{
			name: "the defaults, with the array of tables last and elements at their defaults left out",
			want: setting.Doc{
				Entries: []setting.Entry{
					{Key: keyMax, Doc: "The limit.", Value: int64(5)},
					{Key: "on", Doc: "Whether it is on.", Value: true},
					{Key: keyName, Doc: "A name.", Value: "n"},
					{Key: keyMode, Doc: "The mode.", Value: "a"},
					{Key: keyGlobs, Doc: "The globs.", Value: []string{"g"}},
					{Key: keyAfter, Doc: "Declared after the array of tables.", Value: "z"},
				},
				Arrays: []setting.Array{{Key: keyEntries, Doc: "The entries.", Elems: []setting.Doc{
					{Entries: []setting.Entry{{Key: keyGlob, Value: "d"}, {Key: "compare", Value: compareLines}}},
				}}},
			},
		},
		{
			name: "current values, an empty array of tables stays an entry in place, a nil slice is empty",
			edit: func(s *sample) { s.Max, s.Globs, s.Entries = 9, nil, nil },
			want: setting.Doc{Entries: []setting.Entry{
				{Key: keyMax, Doc: "The limit.", Value: int64(9)},
				{Key: "on", Doc: "Whether it is on.", Value: true},
				{Key: keyName, Doc: "A name.", Value: "n"},
				{Key: keyMode, Doc: "The mode.", Value: "a"},
				{Key: keyGlobs, Doc: "The globs.", Value: []string{}},
				{Key: keyEntries, Doc: "The entries.", Value: []any{}},
				{Key: keyAfter, Doc: "Declared after the array of tables.", Value: "z"},
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := setting.New[sample]()
			if tt.edit != nil {
				tt.edit(s)
			}
			got, err := setting.Write(s)
			if err != nil {
				t.Fatalf("Write: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Write = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestWrite_nestedArrayOfTablesIsAnError(t *testing.T) {
	_, err := setting.Write(setting.New[settingtest.Unwritable]())
	if err == nil || !strings.Contains(err.Error(), "outer[1].inner") {
		t.Errorf("Write error = %v, want one naming outer[1].inner", err)
	}
}

func TestDescribe(t *testing.T) {
	tests := []struct {
		raw  any
		want string
	}{
		{int64(1), "an integer"}, {1.5, "a float"}, {"s", "a string"}, {true, "a boolean"},
		{map[string]any{}, "a table"}, {setting.Table{}, "a table"},
		{[]any{}, anArray}, {[]string{}, anArray}, {[]map[string]any{}, anArray},
		{struct{}{}, "struct {}"},
	}
	for _, tt := range tests {
		if got := setting.Describe(tt.raw); got != tt.want {
			t.Errorf("Describe(%#v) = %q, want %q", tt.raw, got, tt.want)
		}
	}
}
