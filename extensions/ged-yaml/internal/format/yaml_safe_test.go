package format

import (
	"reflect"
	"strings"
	"testing"
)

func TestSafeYAMLAllowsBasicData(t *testing.T) {
	for _, input := range []string{
		"name: app\nenabled: true\ncount: 42\nratio: 1.5\nempty: null\nitems: [a, b, 3]",
		"{name: 'quoted', other: \"double quoted\", nested: {x: false}}",
		"[]", "{}", "null", "~", "true", "123", "1.2", "a string",
		"date: '2026-12-02'\nblob: \"not binary\"",
		"text: |\n  line one\n  line two\n",
		"int: 0xFF\nfloat: 1.2300e+10\nlegacy: yes",
		"!!map {name: !!str 123, n: !!int 10, b: !!bool true, f: !!float 1.5, empty: !!null null}",
		"!!seq [a, b]",
		"z: 1\n---\na: [2, 3]",
		"'<<': ordinary string key",
		"# just a comment", "",
	} {
		t.Run(input, func(t *testing.T) {
			lines := strings.Split(input, "\n")
			want, err := NewYAMLRule(4).ApplyDocument(lines)
			if err != nil {
				t.Fatal(err)
			}
			got, err := NewSafeYAMLRule(4).ApplyDocument(lines)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("safe mode changed formatting: got %q, want %q", got, want)
			}
		})
	}
}

func TestSafeYAMLRejectsExtensions(t *testing.T) {
	for _, tt := range []struct{ name, input, message string }{
		{"custom tag", "x: !custom value", "type"},
		{"serialized object", "x: !ruby/object:Thing {a: 1}", "type"},
		{"python constructor", "x: !!python/object/apply:os.system ['echo hello']", "type"},
		{"timestamp", "date: 2026-12-02", "timestamp"},
		{"explicit timestamp", "date: !!timestamp 2026-12-02", "timestamp"},
		{"binary", "data: !!binary aGVsbG8=", "binary"},
		{"set", "values: !!set {a: null}", "set"},
		{"ordered map", "values: !!omap [{a: 1}]", "omap"},
		{"pairs", "values: !!pairs [{a: 1}]", "pairs"},
		{"unused anchor", "x: &ref hello", "anchors"},
		{"alias", "x: &ref [1, 2]\ny: *ref", "anchors"},
		{"recursive alias", "x: &ref [*ref]", "anchors"},
		{"merge", "x: {<<: {a: 1}}", "keys"},
		{"complex key", "? [a, b]\n: value", "keys"},
		{"number key", "1: value", "keys"},
		{"bool key", "true: value", "keys"},
		{"null key", "null: value", "keys"},
		{"duplicate key", "a: 1\n'a': 2", "duplicate"},
		{"nested extension", "x: [{nested: !custom value}]", "type"},
		{"later document", "ok: true\n---\nx: !custom value", "type"},
		{"infinity", "x: .inf", "non-finite"},
		{"negative infinity", "x: -.Inf", "non-finite"},
		{"nan", "x: .NaN", "non-finite"},
		{"invalid explicit int", "x: !!int hello", "invalid"},
		{"invalid explicit bool", "x: !!bool hello", "invalid"},
		{"invalid explicit null", "x: !!null hello", "invalid"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewSafeYAMLRule(2).ApplyDocument(strings.Split(tt.input, "\n"))
			if err == nil {
				t.Fatalf("expected error, got %q", got)
			}
			if got != nil {
				t.Fatalf("returned partial output: %q", got)
			}
			for _, message := range []string{"pp/yaml/safe", "line", tt.message} {
				if !strings.Contains(err.Error(), message) {
					t.Errorf("expected %q in error, got %v", message, err)
				}
			}
		})
	}
}

func TestSafeYAMLOptIn(t *testing.T) {
	for _, input := range []string{"x: !custom value", "x: &ref [1, 2]\ny: *ref", "date: 2026-12-02", "data: !!binary aGVsbG8="} {
		if _, err := NewYAMLRule(2).ApplyDocument(strings.Split(input, "\n")); err != nil {
			t.Errorf("ordinary YAML should still allow %q: %v", input, err)
		}
	}
}
