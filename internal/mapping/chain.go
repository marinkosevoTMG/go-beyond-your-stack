package mapping

import (
	"context"
	"errors"
)

// Chain asks the LLM first and falls back to the keyword matcher, so its
// callers always get a proposal and never see an LLM failure.
type Chain struct {
	llm     Mapper
	matcher *Matcher
}

// NewChain returns a Chain. Pass Disabled(reason) as llm when there is no
// LLM to ask.
func NewChain(llm Mapper, matcher *Matcher) *Chain {
	return &Chain{llm: llm, matcher: matcher}
}

// Map returns the LLM's proposal with what the matcher alone finds next
// to it, or the matcher's proposal with the reason the LLM was not used.
// It returns an error only when the request itself was cancelled.
func (c *Chain) Map(ctx context.Context, text string) (Proposal, error) {
	fallback, err := c.matcher.Map(ctx, text)
	if err != nil {
		return Proposal{}, err
	}

	p, err := c.llm.Map(ctx, text)
	if err != nil {
		// The request's own context ending is not an LLM failure.
		if ctxErr := ctx.Err(); ctxErr != nil {
			return Proposal{}, ctxErr
		}
		// This is the one place an LLM failure is handled: it becomes
		// the reason shown next to the matcher's proposal.
		fallback.FallbackReason = FailureTransport
		var failure *FailureError
		if errors.As(err, &failure) {
			fallback.FallbackReason = failure.Reason
		}
		return fallback, nil
	}

	for _, req := range fallback.Requirements {
		p.MatcherFound = append(p.MatcherFound, req.Skill)
	}
	return p, nil
}
