package config

import (
	"strings"
	"testing"
)

// defaultsJSON is what Encode writes for the test modules when the file
// configures nothing.
const defaultsJSON = `{
  "gh": {
    "enabled": true,
    "pr-title": {
      "enabled": true
    },
    "labels": {
      "enabled": true
    },
    "size": {
      "enabled": true,
      "limit": 10,
      "names": [],
      "plain": "p"
    }
  },
  "docs": {
    "enabled": true,
    "links": {
      "enabled": true
    },
    "hooks": {
      "base": "main",
      "globs": [
        "a"
      ],
      "entries": [
        {
          "glob": "x",
          "mode": "lines"
        },
        {
          "glob": "y"
        }
      ]
    }
  },
  "bare": {
    "enabled": true
  },
  "quiet": {
    "enabled": false,
    "check": {
      "enabled": true
    }
  }
}
`

func encoded(t *testing.T, config string) string {
	t.Helper()
	_, file, err := load(t, config)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	out, err := file.Encode()
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	return string(out)
}

func TestEncode_defaults(t *testing.T) {
	for _, config := range []string{"", "{}"} {
		if got := encoded(t, config); got != defaultsJSON {
			t.Fatalf("Encode of %q =\n%s\nwant\n%s", config, got, defaultsJSON)
		}
	}
}

func TestEncode_keepsTheFilesValuesAndAddsTheDefaults(t *testing.T) {
	got := encoded(t, `{
		"docs": {"enabled": false, "hooks": {"base": "dev", "entries": [{"glob": "z"}]}},
		"gh": {"size": {"limit": 3, "names": ["a"]}, "labels": {"enabled": false}},
		"quiet": {"enabled": true}
	}`)
	for _, want := range []string{
		`"base": "dev"`,
		`"glob": "z"`,
		`"limit": 3`,
		`"a"`,
		`"labels": {
      "enabled": false
    }`,
		`"quiet": {
    "enabled": true`,
		`"pr-title"`,
		`"plain": "p"`,
		`"globs": [
        "a"
      ]`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Encode does not contain %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, `"glob": "x"`) {
		t.Errorf("the file's entries must replace the default entries:\n%s", got)
	}
	if !strings.HasPrefix(got, `{
  "gh": {`) {
		t.Errorf("modules must come out in registration order, not file order:\n%s", got)
	}
}

func TestEncode_roundTrip(t *testing.T) {
	for _, config := range []string{
		"",
		`{"docs": {"enabled": false, "hooks": {"base": "dev", "globs": ["q", "r"], "entries": []}}, "gh": {"size": {"enabled": false, "limit": 0}}}`,
		`{"quiet": {"enabled": true, "check": {"enabled": false}}, "bare": {"enabled": false}}`,
	} {
		first := encoded(t, config)
		if second := encoded(t, first); second != first {
			t.Errorf("encoding the encoded %q changed it:\n%s\nthen\n%s", config, first, second)
		}
		// Reading the output gives the same effective configuration.
		r1, _, _ := load(t, config)
		r2, _, err := load(t, first)
		if err != nil {
			t.Fatalf("the encoded configuration is invalid: %v", err)
		}
		if got, want := strings.Join(enabled(r2), " "), strings.Join(enabled(r1), " "); got != want {
			t.Errorf("enabled checks after the round trip = %q, want %q", got, want)
		}
	}
}
