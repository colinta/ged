package rule

import (
	"reflect"
	"strings"
	"testing"
)

func TestJSONRule(t *testing.T) {
	tests := []struct {
		name, input, indent, want string
	}{
		{"nested object", `{"b":[1,{"a":true}],"a":null}`, "  ", "{\n  \"b\": [\n    1,\n    {\n      \"a\": true\n    }\n  ],\n  \"a\": null\n}"},
		{"four spaces", `{"a":1}`, "    ", "{\n    \"a\": 1\n}"},
		{"tabs", `{"a":[1]}`, "\t", "{\n\t\"a\": [\n\t\t1\n\t]\n}"},
		{"compact", " {\n \"a\": [1, { \"b\" : true }]\n}\n", "", `{"a":[1,{"b":true}]}`},
		{"compact preserves values", `{"z": 9007199254740993, "x": "<>&\u0061 spaced text", "a": 1.2300e+10}`, "", `{"z":9007199254740993,"x":"<>&\u0061 spaced text","a":1.2300e+10}`},
		{"multiline", " \n{\n \"a\" : 1\n}\n\n", "  ", "{\n  \"a\": 1\n}"},
		{"empty object", "{}", "  ", "{}"},
		{"empty array", "[]", "  ", "[]"},
		{"null", "null", "  ", "null"},
		{"boolean", "true", "  ", "true"},
		{"number", "1.2300e+10", "  ", "1.2300e+10"},
		{"string", `"hello"`, "  ", `"hello"`},
		{"preserve values and order", `{"z":9007199254740993,"a":1.2300e+10,"x":"<>&\u0061","z":2}`, "  ", "{\n  \"z\": 9007199254740993,\n  \"a\": 1.2300e+10,\n  \"x\": \"<>&\\u0061\",\n  \"z\": 2\n}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewJSONRule(tt.indent)
			got, err := r.ApplyDocument(strings.Split(tt.input, "\n"))
			if err != nil {
				t.Fatal(err)
			}
			want := strings.Split(tt.want, "\n")
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got %q, want %q", got, want)
			}
			again, err := r.ApplyDocument(got)
			if err != nil || !reflect.DeepEqual(again, got) {
				t.Fatalf("not idempotent: %q, %v", again, err)
			}
		})
	}
}

func TestJSONRuleInvalidInput(t *testing.T) {
	for _, input := range []string{"", " \n\t", "{", `{"a":1,}`, "undefined", "\u00a0null", "null\u00a0", "{}\n{}", "[1,]", `"unterminated`} {
		t.Run(input, func(t *testing.T) {
			for _, indent := range []string{"  ", ""} {
				got, err := NewJSONRule(indent).ApplyDocument(strings.Split(input, "\n"))
				if err == nil || !strings.Contains(err.Error(), "invalid JSON") {
					t.Fatalf("expected invalid JSON error, got %q, %v", got, err)
				}
				if got != nil {
					t.Fatalf("returned partial output: %q", got)
				}
			}
		})
	}
}

func TestJSONRuleExplain(t *testing.T) {
	for _, tt := range []struct{ indent, want string }{
		{"", "compact JSON"},
		{"  ", "pretty-print JSON with 2-space indentation"},
		{"    ", "pretty-print JSON with 4-space indentation"},
		{"\t", "pretty-print JSON with tab indentation"},
	} {
		if got := NewJSONRule(tt.indent).Explain(); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}
