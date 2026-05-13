package rule

import "testing"

func TestCatRule_PassesThrough(t *testing.T) {
	r := NewCatRule()
	result, err := r.ApplyDocument([]string{"a", "b", "c"})
	assertDocResult(t, result, err, []string{"a", "b", "c"})
}

func TestCatRule_EmptyInput(t *testing.T) {
	r := NewCatRule()
	result, err := r.ApplyDocument([]string{})
	assertDocResult(t, result, err, []string{})
}
