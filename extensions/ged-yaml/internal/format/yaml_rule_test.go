package format

import (
	"reflect"
	"strings"
	"testing"
)

func TestYAMLRule(t *testing.T) {
	for _, tt := range []struct {
		name, input, want string
		indent            int
	}{
		{"nested", "a:\n    b: 1\n    c:\n      - one\n      - two", "a:\n  b: 1\n  c:\n    - one\n    - two", 2},
		{"four spaces", "a:\n b: 1", "a:\n    b: 1", 4},
		{"comments and styles", "# config\nz: 'quoted' # note\na: [1, 2]\n", "# config\nz: 'quoted' # note\na: [1, 2]", 2},
		{"anchors", "defaults: &defaults\n    n: 1\ncopy: *defaults", "defaults: &defaults\n  n: 1\ncopy: *defaults", 2},
		{"multiple documents", "a:\n    n: 1\n---\nb:\n    n: 2", "a:\n  n: 1\n---\nb:\n  n: 2", 2},
		{"scalar spellings", "z: 0xFF\na: 1.2300\nb: yes\nc: !!str 123", "z: 0xFF\na: 1.2300\nb: yes\nc: !!str 123", 2},
		{"literal block", "text: |\n    keep\n      this indented\nx: 1", "text: |\n  keep\n    this indented\nx: 1", 2},
		{"empty", "", "", 2},
		{"comments only", "# hello\n# goodbye", "# hello\n# goodbye", 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := NewYAMLRule(tt.indent)
			got, err := r.ApplyDocument(strings.Split(tt.input, "\n"))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(got, "\n") != tt.want {
				t.Fatalf("got %q, want %q", strings.Join(got, "\n"), tt.want)
			}
			again, err := r.ApplyDocument(got)
			if err != nil || !reflect.DeepEqual(again, got) {
				t.Fatalf("not idempotent: %q, %v", again, err)
			}
		})
	}
}

func TestYAMLRuleErrors(t *testing.T) {
	for _, input := range []string{"a: [", "a:\n\tb: 1", "a: *missing", "a: 1\n---\nb: ["} {
		if got, err := NewYAMLRule(2).ApplyDocument(strings.Split(input, "\n")); err == nil || got != nil {
			t.Errorf("expected error without partial output for %q, got %q, %v", input, got, err)
		}
	}
	if _, err := NewYAMLRule(0).ApplyDocument(nil); err == nil {
		t.Error("expected error for zero indentation")
	}
}
