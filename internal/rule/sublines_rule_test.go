package rule

import "testing"

func TestSublinesRule_SingleMatch_SingleReplacement(t *testing.T) {
	r, err := NewSublinesRule("bbb", "XXX")
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	result, err := r.ApplyDocument([]string{"aaa", "bbb", "ccc"})
	assertDocResult(t, result, err, []string{"aaa", "XXX", "ccc"})
}

func TestSublinesRule_MultipleMatches_OneReplacementEach(t *testing.T) {
	r, err := NewSublinesRule("bbb", "XXX\nYYY")
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	result, err := r.ApplyDocument([]string{"aaa", "bbb", "ccc", "bbb", "ddd"})
	assertDocResult(t, result, err, []string{"aaa", "XXX", "ccc", "YYY", "ddd"})
}

func TestSublinesRule_MoreReplacementsThanMatches(t *testing.T) {
	// Extra replacement lines are inserted after the last match
	r, err := NewSublinesRule("bbb", "XXX\nYYY\nZZZ")
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	result, err := r.ApplyDocument([]string{"aaa", "bbb", "ccc"})
	assertDocResult(t, result, err, []string{"aaa", "XXX", "YYY", "ZZZ", "ccc"})
}

func TestSublinesRule_MoreMatchesThanReplacements(t *testing.T) {
	// Extra matches are deleted
	r, err := NewSublinesRule("bbb", "XXX")
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	result, err := r.ApplyDocument([]string{"aaa", "bbb", "ccc", "bbb", "ddd", "bbb", "eee"})
	assertDocResult(t, result, err, []string{"aaa", "XXX", "ccc", "ddd", "eee"})
}

func TestSublinesRule_NoMatches(t *testing.T) {
	r, err := NewSublinesRule("zzz", "XXX")
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	result, err := r.ApplyDocument([]string{"aaa", "bbb", "ccc"})
	assertDocResult(t, result, err, []string{"aaa", "bbb", "ccc"})
}

func TestSublinesRule_EmptyInput(t *testing.T) {
	r, err := NewSublinesRule("bbb", "XXX")
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	result, err := r.ApplyDocument([]string{})
	assertDocResult(t, result, err, []string{})
}

func TestSublinesRule_RegexPattern(t *testing.T) {
	r, err := NewSublinesRule(`\d+`, "NUM\nNUM2")
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	result, err := r.ApplyDocument([]string{"aaa", "123", "bbb", "456", "ccc"})
	assertDocResult(t, result, err, []string{"aaa", "NUM", "bbb", "NUM2", "ccc"})
}

func TestSublinesRule_MultilineReplacementExhaustOnLastMatch(t *testing.T) {
	// 2 matches, 3 replacements: first match gets line 1, second gets lines 2+3
	r, err := NewSublinesRule("bbb", "XXX\nYYY\nZZZ")
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	result, err := r.ApplyDocument([]string{"aaa", "bbb", "ccc", "bbb", "ddd"})
	assertDocResult(t, result, err, []string{"aaa", "XXX", "ccc", "YYY", "ZZZ", "ddd"})
}

func TestSublinesRule_LiteralPattern(t *testing.T) {
	r, err := NewSublinesRule(`b\.b`, "XXX")
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	// Should NOT match "bXb" — this is regex, b\.b matches literal "b.b"
	result, err := r.ApplyDocument([]string{"aaa", "b.b", "bXb", "ccc"})
	assertDocResult(t, result, err, []string{"aaa", "XXX", "bXb", "ccc"})
}
