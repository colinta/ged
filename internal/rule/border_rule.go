package rule

import "strings"

// BorderRule prepends and appends lines to the document.
// If endText is empty, the same text is used for both begin and end.
type BorderRule struct {
	beginText string
	endText   string
}

// NewBorderRule creates a BorderRule that uses the same text for both ends.
func NewBorderRule(text string) *BorderRule {
	return &BorderRule{beginText: text, endText: text}
}

// NewBorderRuleBeginEnd creates a BorderRule with different begin and end text.
func NewBorderRuleBeginEnd(beginText, endText string) *BorderRule {
	return &BorderRule{beginText: beginText, endText: endText}
}

// ApplyDocument adds the border text to both ends of the document.
func (r *BorderRule) ApplyDocument(lines []string) ([]string, error) {
	begin := strings.Split(r.beginText, "\n")
	end := strings.Split(r.endText, "\n")
	result := make([]string, 0, len(begin)+len(lines)+len(end))
	result = append(result, begin...)
	result = append(result, lines...)
	result = append(result, end...)
	return result, nil
}
