package rule

import "strings"

// ColumnExtractRule extracts the Nth whitespace-delimited column from each line.
// Column numbers are 1-based. If the line has fewer columns, an empty string is returned.
type ColumnExtractRule struct {
	column int // 1-based
}

// NewColumnExtractRule creates a rule that extracts the Nth whitespace column.
func NewColumnExtractRule(column int) *ColumnExtractRule {
	return &ColumnExtractRule{column: column}
}

// Apply splits the line by whitespace and returns the Nth field.
func (r *ColumnExtractRule) Apply(line string, ctx *LineContext) ([]string, error) {
	fields := strings.Fields(line)
	idx := r.column - 1 // convert to 0-based
	if idx < 0 || idx >= len(fields) {
		return []string{""}, nil
	}
	return []string{fields[idx]}, nil
}
