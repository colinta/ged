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

func TestParsePrettyPrintErrors(t *testing.T) {
	for _, input := range []string{
		"pp", "pp/", "pp//4", "pp/yaml", "pp/toml", "pp/markdown",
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
