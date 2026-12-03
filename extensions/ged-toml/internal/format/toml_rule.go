package format

import (
	"fmt"
	"io"
	"strings"

	"github.com/creachadair/tomledit/scanner"
	"github.com/pelletier/go-toml/v2"
)

// TOMLRule normalizes whitespace without changing keys, values, or comments.
type TOMLRule struct{}

// NewTOMLRule creates a TOML formatter with no configurable options.
func NewTOMLRule() *TOMLRule { return &TOMLRule{} }

// ApplyDocument normalizes horizontal spacing and multiline array indentation.
// Line breaks and every non-whitespace token are retained, including raw string
// contents, quoted keys, number spellings, and comments.
func (r *TOMLRule) ApplyDocument(lines []string) ([]string, error) {
	input := strings.Join(lines, "\n")
	var value map[string]any
	if err := toml.Unmarshal([]byte(input), &value); err != nil {
		return nil, fmt.Errorf("pp/toml: invalid TOML: %w", err)
	}

	s := scanner.New(strings.NewReader(input))
	var output strings.Builder
	var containers []scanner.Token
	previous := scanner.Invalid
	lineStart, inValue := true, false
	for {
		if err := s.Next(); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("pp/toml: %w", err)
		}
		token := s.Token()
		if token == scanner.Newline {
			output.WriteByte('\n')
			lineStart, previous = true, scanner.Invalid
			if len(containers) == 0 {
				inValue = false
			}
			continue
		}

		closing := len(containers) > 0 && (token == scanner.RBracket || token == scanner.RInline)
		if lineStart {
			depth := len(containers)
			if closing {
				depth--
			}
			output.WriteString(strings.Repeat("  ", depth))
		} else if tomlNeedsSpace(previous, token) {
			output.WriteByte(' ')
			if token == scanner.Comment {
				output.WriteByte(' ')
			}
		}
		output.Write(s.Text())
		lineStart = false

		switch token {
		case scanner.Equal:
			inValue = true
		case scanner.LBracket:
			if inValue {
				containers = append(containers, token)
			}
		case scanner.LInline:
			containers = append(containers, token)
		case scanner.RBracket, scanner.RInline:
			if closing {
				containers = containers[:len(containers)-1]
			}
		case scanner.Comment:
			// The scanner consumes the comment's terminating newline.
			output.WriteByte('\n')
			lineStart = true
			if len(containers) == 0 {
				inValue = false
			}
		}
		previous = token
	}
	if output.Len() == 0 {
		return nil, nil
	}
	return strings.Split(strings.TrimSuffix(output.String(), "\n"), "\n"), nil
}

func tomlNeedsSpace(previous, token scanner.Token) bool {
	switch {
	case token == scanner.Comment:
		return true
	case token == scanner.Comma, token == scanner.Dot, token == scanner.RBracket:
		return false
	case previous == scanner.Dot, previous == scanner.LBracket:
		return false
	case token == scanner.RInline:
		return previous != scanner.LInline
	case token == scanner.Equal, previous == scanner.Equal,
		previous == scanner.Comma, previous == scanner.LInline:
		return true
	default:
		return false
	}
}
