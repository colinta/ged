package rule

import "testing"

func TestColumnExtractRule_FirstColumn(t *testing.T) {
	r := NewColumnExtractRule(1)
	got, err := r.Apply("hello world foo", &LineContext{LineNum: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != "hello" {
		t.Errorf("got %v, want [\"hello\"]", got)
	}
}

func TestColumnExtractRule_SecondColumn(t *testing.T) {
	r := NewColumnExtractRule(2)
	got, err := r.Apply("hello world foo", &LineContext{LineNum: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != "world" {
		t.Errorf("got %v, want [\"world\"]", got)
	}
}

func TestColumnExtractRule_ThirdColumn(t *testing.T) {
	r := NewColumnExtractRule(3)
	got, err := r.Apply("hello world foo", &LineContext{LineNum: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != "foo" {
		t.Errorf("got %v, want [\"foo\"]", got)
	}
}

func TestColumnExtractRule_OutOfBounds(t *testing.T) {
	r := NewColumnExtractRule(5)
	got, err := r.Apply("hello world", &LineContext{LineNum: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != "" {
		t.Errorf("got %v, want [\"\"]", got)
	}
}

func TestColumnExtractRule_MultipleSpaces(t *testing.T) {
	r := NewColumnExtractRule(2)
	got, err := r.Apply("hello    world", &LineContext{LineNum: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != "world" {
		t.Errorf("got %v, want [\"world\"]", got)
	}
}

func TestColumnExtractRule_Tabs(t *testing.T) {
	r := NewColumnExtractRule(2)
	got, err := r.Apply("hello\tworld", &LineContext{LineNum: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != "world" {
		t.Errorf("got %v, want [\"world\"]", got)
	}
}

func TestColumnExtractRule_LeadingWhitespace(t *testing.T) {
	r := NewColumnExtractRule(1)
	got, err := r.Apply("  hello world", &LineContext{LineNum: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != "hello" {
		t.Errorf("got %v, want [\"hello\"]", got)
	}
}

func TestColumnExtractRule_EmptyLine(t *testing.T) {
	r := NewColumnExtractRule(1)
	got, err := r.Apply("", &LineContext{LineNum: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != "" {
		t.Errorf("got %v, want [\"\"]", got)
	}
}
