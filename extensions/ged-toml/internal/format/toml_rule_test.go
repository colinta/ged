package format

import (
	"reflect"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func TestTOMLRule(t *testing.T) {
	for _, tt := range []struct{ name, input, want string }{
		{"spacing", "z=1\na =  2", "z = 1\na = 2"},
		{"comments and keys", "#config\n'z'  =0xFF #keep\n\"a\" = 'literal'\n", "#config\n'z' = 0xFF  #keep\n\"a\" = 'literal'"},
		{"tables", "[ server . http ] # hi\n port=8080\n[[ server . workers ]]\nname='a'", "[server.http]  # hi\nport = 8080\n[[server.workers]]\nname = 'a'"},
		{"arrays", "a= [ 1,2 , 3, ]", "a = [1, 2, 3,]"},
		{"inline tables", "a={ x=1,y = { z=2 } }", "a = { x = 1, y = { z = 2 } }"},
		{"nested inline array", "a={x=[1,2]}", "a = { x = [1, 2] }"},
		{"multiline array", "a=[\n1, # first\n    [\n 2,\n3\n  ],\n# keep\n4,\n ]", "a = [\n  1,  # first\n  [\n    2,\n    3\n  ],\n  # keep\n  4,\n]"},
		{"empty containers", "a= [ ]\nb={ }", "a = []\nb = {}"},
		{"dates and numbers", "z=1979-05-27 07:32:00Z\na=1.2300e+10\nb=1_000\nc=+inf", "z = 1979-05-27 07:32:00Z\na = 1.2300e+10\nb = 1_000\nc = +inf"},
		{"multiline strings", "a=\"\"\"\n keep  =  this\n    too\n\"\"\"\nb='''\n literal  text\n'''", "a = \"\"\"\n keep  =  this\n    too\n\"\"\"\nb = '''\n literal  text\n'''"},
		{"string punctuation", `a="a = b, # not a comment [x]"`, `a = "a = b, # not a comment [x]"`},
		{"blank lines", "a=1\n\n\n[b]\nc=2", "a = 1\n\n\n[b]\nc = 2"},
		{"comments only", "# hi\n#bye", "# hi\n#bye"},
		{"empty", "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := NewTOMLRule()
			got, err := r.ApplyDocument(strings.Split(tt.input, "\n"))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(got, "\n") != tt.want {
				t.Fatalf("got %q, want %q", strings.Join(got, "\n"), tt.want)
			}
			var before, after map[string]any
			if err := toml.Unmarshal([]byte(tt.input), &before); err != nil {
				t.Fatal(err)
			}
			if err := toml.Unmarshal([]byte(strings.Join(got, "\n")), &after); err != nil {
				t.Fatalf("invalid formatted TOML: %v", err)
			}
			if !reflect.DeepEqual(before, after) {
				t.Fatalf("changed values: %#v vs %#v", before, after)
			}
			again, err := r.ApplyDocument(got)
			if err != nil || !reflect.DeepEqual(again, got) {
				t.Fatalf("not idempotent: %q, %v", again, err)
			}
		})
	}
}

func TestTOMLRuleErrors(t *testing.T) {
	for _, input := range []string{"a =", "a = [", "a: 1", "a = 1\na = 2", "[x]\n[x]", "x = {a=1, a=2}"} {
		if got, err := NewTOMLRule().ApplyDocument(strings.Split(input, "\n")); err == nil || got != nil {
			t.Errorf("expected error without partial output for %q, got %q, %v", input, got, err)
		}
	}
}
