// Package mapping turns a goal written in free text into a proposal: the
// skills and target levels the goal seems to need.
package mapping

import "github.com/marinkosevoTMG/go-beyond-your-stack/internal/plan"

// Source says what produced a proposal.
type Source string

// SourceMatcher marks a proposal found by matching skill names in the text.
const SourceMatcher Source = "keyword matcher"

// Proposal is a goal offered for review. It is never stored as it is:
// the user confirms, changes or discards it first.
type Proposal struct {
	Kind         plan.Kind
	Label        string
	Requirements []plan.Requirement
	Source       Source
}
