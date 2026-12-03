package format

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"gopkg.in/yaml.v3"
)

// YAMLRule formats YAML using spaces, retaining node order, styles, and comments.
type YAMLRule struct {
	indent int
	safe   bool
}

// NewYAMLRule creates a YAML formatter with at least 2 spaces per level.
func NewYAMLRule(indent int) *YAMLRule {
	return &YAMLRule{indent: indent}
}

// NewSafeYAMLRule creates a formatter restricted to JSON-like YAML data.
// This is a subset validator, not a sandbox or a resource-usage limit.
func NewSafeYAMLRule(indent int) *YAMLRule {
	return &YAMLRule{indent: indent, safe: true}
}

// ApplyDocument formats a YAML stream, including streams with multiple documents.
func (r *YAMLRule) ApplyDocument(lines []string) ([]string, error) {
	if r.indent < 2 {
		return nil, fmt.Errorf("pp/yaml: indentation must be at least 2 spaces")
	}
	// Restore the line ending expected by block scalars (the pipeline stores
	// lines without their terminators).
	decoder := yaml.NewDecoder(strings.NewReader(strings.Join(lines, "\n") + "\n"))
	var output bytes.Buffer
	encoder := yaml.NewEncoder(&output)
	encoder.SetIndent(r.indent)
	documents := 0
	for {
		var node yaml.Node
		err := decoder.Decode(&node)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("pp/yaml: invalid YAML: %w", err)
		}
		if r.safe {
			if err := validateSafeYAML(&node); err != nil {
				return nil, fmt.Errorf("pp/yaml/safe: %w", err)
			}
		}
		if err := encoder.Encode(&node); err != nil {
			return nil, fmt.Errorf("pp/yaml: %w", err)
		}
		documents++
	}
	if documents == 0 {
		// The decoder doesn't return a node for empty/comment-only streams.
		return lines, nil
	}
	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("pp/yaml: %w", err)
	}
	return strings.Split(strings.TrimSuffix(output.String(), "\n"), "\n"), nil
}
