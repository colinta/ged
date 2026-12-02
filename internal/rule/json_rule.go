package rule

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// JSONRule formats a JSON document without changing key order or values.
type JSONRule struct {
	indent string
}

// NewJSONRule creates a JSON formatter with the given indentation per level.
// An empty indent produces compact JSON.
func NewJSONRule(indent string) *JSONRule {
	return &JSONRule{indent: indent}
}

// ApplyDocument formats one complete JSON value, which may span multiple lines.
func (r *JSONRule) ApplyDocument(lines []string) ([]string, error) {
	input := strings.Trim(strings.Join(lines, "\n"), " \t\r\n")
	var output bytes.Buffer
	// Work on the original JSON rather than decoding into Go values,
	// preserving number precision, key order, and string escape sequences.
	var err error
	if r.indent == "" {
		err = json.Compact(&output, []byte(input))
	} else {
		err = json.Indent(&output, []byte(input), "", r.indent)
	}
	if err != nil {
		return nil, fmt.Errorf("pp/json: invalid JSON: %w", err)
	}
	return strings.Split(output.String(), "\n"), nil
}
