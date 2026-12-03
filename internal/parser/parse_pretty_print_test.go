package parser

import (
	"strings"
	"testing"

	"github.com/colinta/ged/internal/rule"
)

func TestParsePrettyPrint(t *testing.T) {
	for _, prefix := range []string{"json", "pp/json"} {
		for _, tt := range []struct{ suffix, indent string }{
			{"", "  "}, {"/", "  "}, {"/2", "  "}, {"/4", "    "},
			{"/4/", "    "}, {"/0", ""}, {"/0/", ""}, {"/12", strings.Repeat(" ", 12)},
			{"/t", "\t"}, {"/ta", "\t"}, {"/tab", "\t"}, {"/tabs", "\t"},
		} {
			t.Run(prefix+tt.suffix, func(t *testing.T) {
				parsed, err := ParseRule(prefix + tt.suffix)
				if err != nil {
					t.Fatal(err)
				}
				r, ok := parsed.(*rule.JSONRule)
				if !ok {
					t.Fatalf("expected *rule.JSONRule, got %T", parsed)
				}
				got, err := r.ApplyDocument([]string{`{"a":1}`})
				want := "{\n" + tt.indent + "\"a\": 1\n}"
				if tt.indent == "" {
					want = `{"a":1}`
				}
				if err != nil || strings.Join(got, "\n") != want {
					t.Fatalf("got %q, %v; want %q", got, err, want)
				}
			})
		}
	}
	for _, input := range []string{"pp|json|4", "json:4"} {
		t.Run(input, func(t *testing.T) {
			if _, err := ParseRule(input); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestParseYAMLAndTOML(t *testing.T) {
	for _, tt := range []struct{ input, want string }{
		{"yaml", "pretty-print YAML with 2-space indentation"},
		{"pp/yaml", "pretty-print YAML with 2-space indentation"},
		{"yaml/4", "pretty-print YAML with 4-space indentation"},
		{"pp/yaml/4/", "pretty-print YAML with 4-space indentation"},
		{"pp|yaml|4", "pretty-print YAML with 4-space indentation"},
		{"yaml/safe", "validate JSON-like YAML and pretty-print with 2-space indentation"},
		{"pp/yaml/safe", "validate JSON-like YAML and pretty-print with 2-space indentation"},
		{"yaml/4/safe", "validate JSON-like YAML and pretty-print with 4-space indentation"},
		{"pp/yaml/safe/4/", "validate JSON-like YAML and pretty-print with 4-space indentation"},
		{"toml", "format TOML spacing"},
		{"pp/toml", "format TOML spacing"},
		{"toml/", "format TOML spacing"},
		{"pp/toml/", "format TOML spacing"},
	} {
		t.Run(tt.input, func(t *testing.T) {
			parsed, err := ParseRule(tt.input)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := parsed.(rule.DocumentRule); !ok {
				t.Fatalf("expected DocumentRule, got %T", parsed)
			}
			if got := parsed.(rule.Explainer).Explain(); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParsePrettyPrintErrors(t *testing.T) {
	for _, input := range []string{
		"pp", "pp/", "pp//4", "pp/markdown",
		"yaml/0", "yaml/1", "pp/yaml/tabs", "yaml/t", "yaml/ta", "yaml/tab",
		"yaml/-1", "yaml/1.5", "yaml/4/extra", "toml/2", "pp/toml/tabs",
		"yaml/safe/safe", "yaml/4/safe/2", "yaml/safe/0", "yaml/safe/tabs",
		"json/safe", "toml/safe", "yaml/unsafe",
		"json/nope", "pp/json/spaces", "json/-1", "json/1.5", "json/+2",
		"json/99999999999999999999999999", "json/4/extra", "pp/json/4/tabs",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := ParseRule(input); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
