package rule

import (
	"testing"
)

// helper to check document rule results
func assertDocResult(t *testing.T, got []string, err error, want []string) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("got %d lines %v, want %d lines %v", len(got), got, len(want), want)
	}
	for i, v := range got {
		if v != want[i] {
			t.Errorf("line %d: got %q, want %q", i, v, want[i])
		}
	}
}

// --- SortRule (alphabetical) ---

func TestSortRule_SortsAlphabetically(t *testing.T) {
	r := NewSortRule()
	result, err := r.ApplyDocument([]string{"c", "a", "b"})
	assertDocResult(t, result, err, []string{"a", "b", "c"})
}

func TestSortRule_EmptyInput(t *testing.T) {
	r := NewSortRule()
	result, err := r.ApplyDocument([]string{})
	assertDocResult(t, result, err, []string{})
}

func TestSortRule_SingleLine(t *testing.T) {
	r := NewSortRule()
	result, err := r.ApplyDocument([]string{"only"})
	assertDocResult(t, result, err, []string{"only"})
}

func TestSortRule_DoesNotMutateInput(t *testing.T) {
	r := NewSortRule()
	input := []string{"c", "a", "b"}
	_, _ = r.ApplyDocument(input)

	if input[0] != "c" || input[1] != "a" || input[2] != "b" {
		t.Errorf("input was mutated: %v", input)
	}
}

// --- SortPatternRule (sort by matched portion) ---

func TestSortPatternRule_SortByMatch(t *testing.T) {
	r, err := NewSortPatternRule("^.")
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	result, err := r.ApplyDocument([]string{"b-cherry", "a-apple", "c-banana"})
	assertDocResult(t, result, err, []string{"a-apple", "b-cherry", "c-banana"})
}

func TestSortPatternRule_SortByNumber(t *testing.T) {
	r, err := NewSortPatternRule(`\d+`)
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	result, err := r.ApplyDocument([]string{"item 3", "item 1", "item 2"})
	assertDocResult(t, result, err, []string{"item 1", "item 2", "item 3"})
}

func TestSortPatternRule_NoMatch_SortsAlphabetically(t *testing.T) {
	r, err := NewSortPatternRule(`\d+`)
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	result, err := r.ApplyDocument([]string{"cherry", "apple", "banana"})
	assertDocResult(t, result, err, []string{"apple", "banana", "cherry"})
}

func TestSortPatternRule_CaseInsensitive(t *testing.T) {
	r, err := NewSortPatternRule("^.", WithIgnoreCase())
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	result, err := r.ApplyDocument([]string{"Banana", "apple", "Cherry"})
	assertDocResult(t, result, err, []string{"apple", "Banana", "Cherry"})
}

func TestSortPatternRule_EmptyInput(t *testing.T) {
	r, err := NewSortPatternRule("^.")
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	result, err := r.ApplyDocument([]string{})
	assertDocResult(t, result, err, []string{})
}

// --- SortNumericRule ---

func TestSortNumericRule_BasicNumbers(t *testing.T) {
	r := NewSortNumericRule()
	result, err := r.ApplyDocument([]string{"10", "2", "1", "20"})
	assertDocResult(t, result, err, []string{"1", "2", "10", "20"})
}

func TestSortNumericRule_NumbersInText(t *testing.T) {
	r := NewSortNumericRule()
	result, err := r.ApplyDocument([]string{"item 10", "item 2", "item 1"})
	assertDocResult(t, result, err, []string{"item 1", "item 2", "item 10"})
}

func TestSortNumericRule_PrefixedNumbers(t *testing.T) {
	r := NewSortNumericRule()
	result, err := r.ApplyDocument([]string{"3 cherry", "1 apple", "2 banana"})
	assertDocResult(t, result, err, []string{"1 apple", "2 banana", "3 cherry"})
}

func TestSortNumericRule_NegativeNumbers(t *testing.T) {
	r := NewSortNumericRule()
	result, err := r.ApplyDocument([]string{"10", "-5", "3", "-1"})
	assertDocResult(t, result, err, []string{"-5", "-1", "3", "10"})
}

func TestSortNumericRule_FloatingPoint(t *testing.T) {
	r := NewSortNumericRule()
	result, err := r.ApplyDocument([]string{"1.5", "1.10", "0.9", "2"})
	assertDocResult(t, result, err, []string{"0.9", "1.10", "1.5", "2"})
}

func TestSortNumericRule_NoNumbers_SortsAlphabetically(t *testing.T) {
	r := NewSortNumericRule()
	result, err := r.ApplyDocument([]string{"cherry", "1 apple", "banana"})
	assertDocResult(t, result, err, []string{"1 apple", "banana", "cherry"})
}

func TestSortNumericRule_EmptyInput(t *testing.T) {
	r := NewSortNumericRule()
	result, err := r.ApplyDocument([]string{})
	assertDocResult(t, result, err, []string{})
}

// --- SortNumericPatternRule ---

func TestSortNumericPatternRule_SortByMatchedNumber(t *testing.T) {
	r, err := NewSortNumericPatternRule(`id=(\d+)`, 1)
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	result, err := r.ApplyDocument([]string{"id=10 foo", "id=2 bar", "id=1 baz"})
	assertDocResult(t, result, err, []string{"id=1 baz", "id=2 bar", "id=10 foo"})
}

func TestSortNumericPatternRule_Group0(t *testing.T) {
	r, err := NewSortNumericPatternRule(`\d+`, 0)
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	result, err := r.ApplyDocument([]string{"item 10", "item 2", "item 1"})
	assertDocResult(t, result, err, []string{"item 1", "item 2", "item 10"})
}

func TestSortNumericPatternRule_NoMatch_SortsToEnd(t *testing.T) {
	r, err := NewSortNumericPatternRule(`\d+`, 0)
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	result, err := r.ApplyDocument([]string{"no-number", "item 2", "item 1"})
	assertDocResult(t, result, err, []string{"item 1", "item 2", "no-number"})
}

func TestSortNumericPatternRule_EmptyInput(t *testing.T) {
	r, err := NewSortNumericPatternRule(`\d+`, 0)
	if err != nil {
		t.Fatalf("failed to create rule: %v", err)
	}
	result, err := r.ApplyDocument([]string{})
	assertDocResult(t, result, err, []string{})
}
