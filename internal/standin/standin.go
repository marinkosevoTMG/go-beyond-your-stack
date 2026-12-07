// Package standin provides an LLM endpoint that misbehaves on purpose.
// The service points its real LLM client at it to show, and to test, what
// happens when a call fails. Nothing leaves the machine and no key is used.
package standin

import (
	"io"
	"net/http"
	"time"
)

// The paths of the endpoint, one per way of failing.
const (
	PathStatus  = "/demo/llm/status"  // answers with an error status
	PathTimeout = "/demo/llm/timeout" // never answers
	PathGarbage = "/demo/llm/garbage" // answers with text that is not a proposal
)

// maxHold bounds how long the timeout path keeps a request, in case a
// caller never gives up.
const maxHold = 2 * time.Minute

// Handler returns the endpoint.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+PathStatus, handleStatus)
	mux.HandleFunc("POST "+PathTimeout, handleTimeout)
	mux.HandleFunc("POST "+PathGarbage, handleGarbage)
	return mux
}

// handleStatus answers the way the provider does when a model is down.
func handleStatus(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadGateway)
	_, _ = io.WriteString(w, `{"error":{"code":502,"message":"The stand-in endpoint always fails."}}`)
}

// handleTimeout holds the request until the caller gives up. The body is
// read first: the server only notices that a caller has gone once it has.
func handleTimeout(_ http.ResponseWriter, r *http.Request) {
	_, _ = io.Copy(io.Discard, r.Body)
	select {
	case <-r.Context().Done():
	case <-time.After(maxHold):
	}
}

// handleGarbage answers with a well-formed response whose content is
// prose, as a model without structured output might write.
func handleGarbage(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"Sure! Here are some skills you might want to learn: quite a few, really."}}],"usage":{"prompt_tokens":0,"completion_tokens":0}}`)
}
