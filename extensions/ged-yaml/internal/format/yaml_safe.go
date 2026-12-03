package format

import (
	"fmt"
	"math"

	"gopkg.in/yaml.v3"
)

// validateSafeYAML walks syntax nodes without expanding aliases or constructing
// tagged values. Allowed tags must also match their node kind.
func validateSafeYAML(node *yaml.Node) error {
	fail := func(reason string) error {
		return fmt.Errorf("line %d, column %d: %s", node.Line, node.Column, reason)
	}
	if node.Anchor != "" || node.Kind == yaml.AliasNode {
		return fail("anchors and aliases are not allowed")
	}
	switch node.Kind {
	case yaml.DocumentNode:
		// Each document in a stream is checked independently.
	case yaml.MappingNode:
		if node.ShortTag() != "!!map" {
			return fail(fmt.Sprintf("type %q is not allowed", node.Tag))
		}
		keys := make(map[string]bool)
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			if key.Kind != yaml.ScalarNode || key.ShortTag() != "!!str" {
				return fmt.Errorf("line %d, column %d: object keys must be strings (no merge keys)", key.Line, key.Column)
			}
			if keys[key.Value] {
				return fmt.Errorf("line %d, column %d: duplicate object key %q", key.Line, key.Column, key.Value)
			}
			keys[key.Value] = true
		}
	case yaml.SequenceNode:
		if node.ShortTag() != "!!seq" {
			return fail(fmt.Sprintf("type %q is not allowed", node.Tag))
		}
	case yaml.ScalarNode:
		switch node.ShortTag() {
		case "!!str":
		case "!!null", "!!bool", "!!int", "!!float":
			// Validate explicit tags too (e.g. !!int "not-a-number").
			var value any
			if err := node.Decode(&value); err != nil {
				return fail(fmt.Sprintf("invalid %s value: %v", node.ShortTag(), err))
			}
			if n, ok := value.(float64); ok && (math.IsNaN(n) || math.IsInf(n, 0)) {
				return fail("non-finite numbers are not allowed")
			}
		default:
			return fail(fmt.Sprintf("type %q is not allowed; quote it to use a string", node.Tag))
		}
	default:
		return fail("unsupported YAML node")
	}
	for _, child := range node.Content {
		if err := validateSafeYAML(child); err != nil {
			return err
		}
	}
	return nil
}
