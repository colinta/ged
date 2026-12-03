package rule

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/colinta/ged/internal/extension"
)

// ExtensionRule invokes only an authenticated, explicitly installed formatter.
// Format options are checked here for --explain and again by the extension.
type ExtensionRule struct {
	name, description string
	args              []string
}

func NewYAMLRule(indent int) *ExtensionRule {
	return &ExtensionRule{name: "yaml", args: []string{strconv.Itoa(indent)},
		description: fmt.Sprintf("pretty-print YAML with %d-space indentation", indent)}
}

func NewSafeYAMLRule(indent int) *ExtensionRule {
	return &ExtensionRule{name: "yaml", args: []string{strconv.Itoa(indent), "safe"},
		description: fmt.Sprintf("validate JSON-like YAML and pretty-print with %d-space indentation", indent)}
}

func NewTOMLRule() *ExtensionRule {
	return &ExtensionRule{name: "toml", description: "format TOML spacing"}
}

func (r *ExtensionRule) Explain() string { return r.description }

func (r *ExtensionRule) ApplyDocument(lines []string) ([]string, error) {
	var input []byte
	if len(lines) > 0 {
		input = []byte(strings.Join(lines, "\n") + "\n")
	}
	output, err := extension.Run(r.name, r.args, input)
	if err != nil {
		return nil, err
	}
	if len(output) == 0 {
		if strings.TrimSpace(string(input)) != "" {
			return nil, fmt.Errorf("pp/%s: extension returned no output for a non-empty document", r.name)
		}
		return nil, nil
	}
	return strings.Split(strings.TrimSuffix(string(output), "\n"), "\n"), nil
}
