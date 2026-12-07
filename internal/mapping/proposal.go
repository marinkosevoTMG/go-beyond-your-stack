// Package mapping turns a goal written in free text into a proposal: the
// skills and target levels the goal seems to need.
package mapping

import (
	"context"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/plan"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
)

// MaxTextLen is the longest goal text a mapper accepts, in bytes. Callers
// are expected to enforce their own, smaller limit and say so to the user.
const MaxTextLen = 4000

// Source says what produced a proposal.
type Source string

// The sources of a proposal.
const (
	SourceLLM     Source = "LLM"
	SourceMatcher Source = "keyword matcher"
)

// Proposal is a goal offered for review. It is never stored as it is:
// the user confirms, changes or discards it first.
type Proposal struct {
	Kind         plan.Kind
	Label        string
	Requirements []plan.Requirement
	Source       Source

	// FallbackReason says why the LLM was not the source. It is empty
	// when the LLM was.
	FallbackReason Failure
	// Discarded counts the model's suggestions that were dropped because
	// they named no skill of the graph, repeated one, or had no valid level.
	Discarded int
	// MatcherFound lists what the keyword matcher alone finds in the same
	// text. It is set only when the LLM is the source, to show the difference.
	MatcherFound []skill.ID
}

// Mapper turns goal text into a proposal.
type Mapper interface {
	Map(ctx context.Context, text string) (Proposal, error)
}
