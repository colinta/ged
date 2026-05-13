package rule

import (
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/dlclark/regexp2"
)

// SortRule sorts all lines alphabetically.
type SortRule struct{}

// NewSortRule creates a new SortRule.
func NewSortRule() *SortRule {
	return &SortRule{}
}

// ApplyDocument sorts the lines alphabetically and returns a new slice.
func (r *SortRule) ApplyDocument(lines []string) ([]string, error) {
	sorted := make([]string, len(lines))
	copy(sorted, lines)
	sort.Strings(sorted)
	return sorted, nil
}

// SortPatternRule sorts lines by the matched portion of a regex pattern.
// If a line doesn't match, the full line is used as the sort key.
type SortPatternRule struct {
	pattern    *regexp2.Regexp
	ignoreCase bool
}

// NewSortPatternRule creates a sort rule that extracts the matched portion for comparison.
func NewSortPatternRule(pattern string, opts ...RuleOption) (*SortPatternRule, error) {
	cfg := buildConfig(opts)
	compiled, err := CompilePattern(pattern, opts...)
	if err != nil {
		return nil, err
	}
	return &SortPatternRule{pattern: compiled, ignoreCase: cfg.ignoreCase}, nil
}

func (r *SortPatternRule) keyFor(line string) string {
	m, err := r.pattern.FindStringMatch(line)
	if err != nil || m == nil {
		return line
	}
	key := m.String()
	if r.ignoreCase {
		key = strings.ToLower(key)
	}
	return key
}

// ApplyDocument sorts the lines by the matched portion of the pattern.
func (r *SortPatternRule) ApplyDocument(lines []string) ([]string, error) {
	sorted := make([]string, len(lines))
	copy(sorted, lines)
	sort.SliceStable(sorted, func(i, j int) bool {
		return r.keyFor(sorted[i]) < r.keyFor(sorted[j])
	})
	return sorted, nil
}

// firstNumberRe matches an optional negative sign followed by digits, optionally with a decimal part.
var firstNumberRe = regexp.MustCompile(`-?\d+(\.\d+)?`)

// SortNumericRule sorts lines numerically by the first number found in each line.
// Lines without numbers sort to the end, alphabetically among themselves.
type SortNumericRule struct{}

// NewSortNumericRule creates a new numeric sort rule.
func NewSortNumericRule() *SortNumericRule {
	return &SortNumericRule{}
}

func extractFirstNumber(line string) (float64, bool) {
	m := firstNumberRe.FindString(line)
	if m == "" {
		return 0, false
	}
	n, err := strconv.ParseFloat(m, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

// ApplyDocument sorts lines by the first number found in each line.
func (r *SortNumericRule) ApplyDocument(lines []string) ([]string, error) {
	sorted := make([]string, len(lines))
	copy(sorted, lines)
	sort.SliceStable(sorted, func(i, j int) bool {
		ni, oki := extractFirstNumber(sorted[i])
		nj, okj := extractFirstNumber(sorted[j])
		if oki && okj {
			return ni < nj
		}
		if oki != okj {
			return oki // lines with numbers come first
		}
		// Both have no numbers — sort alphabetically
		return sorted[i] < sorted[j]
	})
	return sorted, nil
}

// SortNumericPatternRule sorts lines numerically by a number extracted via regex.
type SortNumericPatternRule struct {
	pattern  *regexp2.Regexp
	groupNum int // 0 = full match, 1-9 = capture group
}

// NewSortNumericPatternRule creates a numeric sort rule using a regex pattern.
func NewSortNumericPatternRule(pattern string, groupNum int, opts ...RuleOption) (*SortNumericPatternRule, error) {
	compiled, err := CompilePattern(pattern, opts...)
	if err != nil {
		return nil, err
	}
	return &SortNumericPatternRule{pattern: compiled, groupNum: groupNum}, nil
}

func (r *SortNumericPatternRule) numFor(line string) float64 {
	m, err := r.pattern.FindStringMatch(line)
	if err != nil || m == nil {
		return math.MaxFloat64
	}

	groups := m.Groups()
	var text string
	if r.groupNum > 0 && r.groupNum < len(groups) && groups[r.groupNum].Length > 0 {
		text = groups[r.groupNum].String()
	} else {
		text = groups[0].String()
	}

	n, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return math.MaxFloat64
	}
	return n
}

// ApplyDocument sorts lines by the number extracted via the pattern.
func (r *SortNumericPatternRule) ApplyDocument(lines []string) ([]string, error) {
	sorted := make([]string, len(lines))
	copy(sorted, lines)
	sort.SliceStable(sorted, func(i, j int) bool {
		ni := r.numFor(sorted[i])
		nj := r.numFor(sorted[j])
		if ni != nj {
			return ni < nj
		}
		return sorted[i] < sorted[j]
	})
	return sorted, nil
}
