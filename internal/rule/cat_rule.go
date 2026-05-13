package rule

// CatRule is a document rule that passes all lines through unchanged.
// Its purpose is to act as a document-rule boundary so that line numbers
// are reset for subsequent rules (line rules before cat and after cat
// are processed in separate passes).
type CatRule struct{}

// NewCatRule creates a new CatRule.
func NewCatRule() *CatRule {
	return &CatRule{}
}

// ApplyDocument returns the lines unchanged.
func (r *CatRule) ApplyDocument(lines []string) ([]string, error) {
	return lines, nil
}
