package rule

import "testing"

func TestBorderRule_SameText(t *testing.T) {
	r := NewBorderRule("---")
	result, err := r.ApplyDocument([]string{"a", "b"})
	assertDocResult(t, result, err, []string{"---", "a", "b", "---"})
}

func TestBorderRule_DifferentBeginEnd(t *testing.T) {
	r := NewBorderRuleBeginEnd("HEAD", "FOOT")
	result, err := r.ApplyDocument([]string{"a", "b"})
	assertDocResult(t, result, err, []string{"HEAD", "a", "b", "FOOT"})
}

func TestBorderRule_DifferentBeginEnd_Multiline(t *testing.T) {
	r := NewBorderRuleBeginEnd("h1\nh2", "f1\nf2")
	result, err := r.ApplyDocument([]string{"a"})
	assertDocResult(t, result, err, []string{"h1", "h2", "a", "f1", "f2"})
}

func TestBorderRule_EmptyInput(t *testing.T) {
	r := NewBorderRuleBeginEnd("HEAD", "FOOT")
	result, err := r.ApplyDocument([]string{})
	assertDocResult(t, result, err, []string{"HEAD", "FOOT"})
}
