package rule

import (
	"strings"

	"github.com/dlclark/regexp2"
)

// SublinesRule is a document rule that replaces lines matching a pattern
// with lines from a replacement list, one replacement per match.
// If there are more replacement lines than matches, the extras are inserted
// after the last match. If there are more matches than replacements, the
// extra matches are deleted.
type SublinesRule struct {
	pattern      *regexp2.Regexp
	replacements []string
}

// NewSublinesRule creates a new SublinesRule. The replacement string may
// contain newlines to provide multiple replacement lines.
func NewSublinesRule(pattern string, replacement string, opts ...RuleOption) (*SublinesRule, error) {
	compiled, err := CompilePattern(pattern, opts...)
	if err != nil {
		return nil, err
	}
	replacements := strings.Split(replacement, "\n")
	return &SublinesRule{pattern: compiled, replacements: replacements}, nil
}

// ApplyDocument replaces matching lines with replacement lines.
func (r *SublinesRule) ApplyDocument(lines []string) ([]string, error) {
	if len(lines) == 0 {
		return lines, nil
	}

	// Find all match indices first so we know which is the last match
	var matchIndices []int
	for i, line := range lines {
		m, err := r.pattern.FindStringMatch(line)
		if err == nil && m != nil {
			matchIndices = append(matchIndices, i)
		}
	}

	if len(matchIndices) == 0 {
		return lines, nil
	}

	replIdx := 0
	var result []string

	for i, line := range lines {
		isMatch := replIdx < len(matchIndices) && matchIndices[replIdx] == i
		if !isMatch {
			result = append(result, line)
			continue
		}

		if replIdx < len(r.replacements) {
			result = append(result, r.replacements[replIdx])
			// If this is the last match, dump all remaining replacements here
			if replIdx == len(matchIndices)-1 {
				for j := replIdx + 1; j < len(r.replacements); j++ {
					result = append(result, r.replacements[j])
				}
			}
		}
		// else: more matches than replacements — delete this line
		replIdx++
	}

	return result, nil
}
