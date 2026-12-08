package mapping

import (
	"context"
	"fmt"
)

// Failure is a category of reasons why the LLM gave no usable proposal.
type Failure string

// The failure categories.
const (
	FailureOff           Failure = "off"
	FailureNoKey         Failure = "no-key"
	FailureNoModel       Failure = "no-model"
	FailureTimeout       Failure = "timeout"
	FailureTransport     Failure = "transport"
	FailureStatus        Failure = "error-status"
	FailureAuth          Failure = "key-rejected"
	FailureRateLimit     Failure = "rate-limit"
	FailureErrorBody     Failure = "error-body"
	FailureUnparsable    Failure = "unparsable"
	FailureSchema        Failure = "schema"
	FailureNothingValid  Failure = "nothing-valid"
	FailureNoSuggestions Failure = "no-suggestions"
)

var failureMessages = map[Failure]string{
	FailureOff:           "the LLM is switched off",
	FailureNoKey:         "the LLM is switched on, but no API key is set",
	FailureNoModel:       "the LLM is switched on, but no model is set",
	FailureTimeout:       "the LLM did not answer in time",
	FailureTransport:     "the LLM service could not be reached",
	FailureStatus:        "the LLM service answered with an error",
	FailureAuth:          "the LLM service rejected the API key",
	FailureRateLimit:     "the LLM service is limiting requests right now",
	FailureErrorBody:     "the LLM service reported an error while answering",
	FailureUnparsable:    "the LLM's answer could not be read",
	FailureSchema:        "the LLM's answer did not have the expected shape",
	FailureNothingValid:  "none of the LLM's suggestions is a skill of the skill graph",
	FailureNoSuggestions: "the LLM found nothing in your text that maps to the skill graph",
}

// Failures returns every failure category.
func Failures() []Failure {
	return []Failure{
		FailureOff, FailureNoKey, FailureNoModel, FailureTimeout, FailureTransport, FailureStatus, FailureAuth,
		FailureRateLimit, FailureErrorBody, FailureUnparsable, FailureSchema, FailureNothingValid, FailureNoSuggestions,
	}
}

// Message describes the failure in words a user can be shown.
func (f Failure) Message() string {
	if msg, ok := failureMessages[f]; ok {
		return msg
	}
	return string(f)
}

// FailureError is the error an LLM mapper returns. Reason is the category
// shown to the user. Err, when set, is the underlying error; it can quote
// the provider or the model, so it is not logged. Status is the HTTP
// status of the provider's answer when that is what failed.
type FailureError struct {
	Reason Failure
	Err    error
	Status int
}

func (e *FailureError) Error() string {
	if e.Err == nil {
		return "llm: " + string(e.Reason)
	}
	return fmt.Sprintf("llm: %s: %v", e.Reason, e.Err)
}

func (e *FailureError) Unwrap() error { return e.Err }

// fail builds a FailureError.
func fail(reason Failure, err error) *FailureError {
	return &FailureError{Reason: reason, Err: err}
}

// disabled is a Mapper that never calls anything.
type disabled struct {
	reason Failure
}

// Disabled returns a Mapper that always fails with the given reason. It
// stands in for the LLM when the LLM is off or not configured.
func Disabled(reason Failure) Mapper {
	return disabled{reason: reason}
}

func (d disabled) Map(context.Context, string) (Proposal, error) {
	return Proposal{}, fail(d.reason, nil)
}
