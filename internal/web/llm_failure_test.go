package web

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/mapping"
)

// stall holds a request until the caller gives up. The body is read
// first: the server only notices that a client has gone once it has.
func stall(_ http.ResponseWriter, r *http.Request) {
	_, _ = io.Copy(io.Discard, r.Body)
	<-r.Context().Done()
}

func reply(code int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(code)
		_, _ = io.WriteString(w, body)
	}
}

// TestEveryLLMFailureEndsInAUsableReviewPage forces each kind of failure
// through the real LLM client and the real pages. Whatever goes wrong,
// the user gets the keyword matcher's proposal and is told why.
func TestEveryLLMFailureEndsInAUsableReviewPage(t *testing.T) {
	const llmTimeout = 200 * time.Millisecond

	tests := []struct {
		name string
		// llm builds what stands in the LLM's place.
		llm        func(t *testing.T, logs io.Writer) mapping.Mapper
		wantReason string
	}{
		{
			name:       "the LLM is off",
			llm:        func(*testing.T, io.Writer) mapping.Mapper { return mapping.Disabled(mapping.FailureOff) },
			wantReason: "the LLM is switched off",
		},
		{
			name:       "the LLM is on without a key",
			llm:        func(*testing.T, io.Writer) mapping.Mapper { return mapping.Disabled(mapping.FailureNoKey) },
			wantReason: "no API key is set",
		},
		{
			name:       "the LLM is on without a model",
			llm:        func(*testing.T, io.Writer) mapping.Mapper { return mapping.Disabled(mapping.FailureNoModel) },
			wantReason: "no model is set",
		},
		{
			name:       "timeout",
			llm:        func(t *testing.T, logs io.Writer) mapping.Mapper { return llmAt(t, logs, llmTimeout, stall) },
			wantReason: "did not answer in time",
		},
		{
			name: "transport error",
			llm: func(t *testing.T, logs io.Writer) mapping.Mapper {
				// The connection is cut without an answer.
				return llmAt(t, logs, llmTimeout, func(w http.ResponseWriter, _ *http.Request) {
					conn, _, err := w.(http.Hijacker).Hijack()
					if err != nil {
						t.Errorf("hijacking the connection: %v", err)
						return
					}
					conn.Close()
				})
			},
			wantReason: "could not be reached",
		},
		{
			name: "error status",
			llm: func(t *testing.T, logs io.Writer) mapping.Mapper {
				return llmAt(t, logs, llmTimeout, reply(http.StatusInternalServerError, `{"error":{"code":500}}`))
			},
			wantReason: "answered with an error",
		},
		{
			name: "rate limit",
			llm: func(t *testing.T, logs io.Writer) mapping.Mapper {
				return llmAt(t, logs, llmTimeout, reply(http.StatusTooManyRequests, `{"error":{"code":429}}`))
			},
			wantReason: "limiting requests",
		},
		{
			name: "error body with a success status",
			llm: func(t *testing.T, logs io.Writer) mapping.Mapper {
				return llmAt(t, logs, llmTimeout, reply(http.StatusOK, `{"error":{"code":502,"message":"provider failed"}}`))
			},
			wantReason: "reported an error while answering",
		},
		{
			name: "unparsable output",
			llm: func(t *testing.T, logs io.Writer) mapping.Mapper {
				return llmAt(t, logs, llmTimeout, reply(http.StatusOK, completionBody(t, "Sure! You need Go and Docker.")))
			},
			wantReason: "could not be read",
		},
		{
			name: "schema violation",
			llm: func(t *testing.T, logs io.Writer) mapping.Mapper {
				return llmAt(t, logs, llmTimeout, reply(http.StatusOK, completionBody(t, `{"kind":"role","skills":["Go"]}`)))
			},
			wantReason: "did not have the expected shape",
		},
		{
			name: "all suggestions invalid",
			llm: func(t *testing.T, logs io.Writer) mapping.Mapper {
				return llmAt(t, logs, llmTimeout, reply(http.StatusOK, completionBody(t,
					modelAnswer(t, "role", "Backend", modelReq{99999, "working"}, modelReq{-5, "advanced"}))))
			},
			wantReason: "none of the LLM&#39;s suggestions is a skill of the skill graph",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			h := newTestHandlerWithLLM(t, filepath.Join(t.TempDir(), "data.json"), tt.llm(t, &logs))

			start := time.Now()
			rec := postForm(t, h, "/users/php-developer/goal/proposal", url.Values{"text": {demoSentence}})
			elapsed := time.Since(start)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body)
			}
			body := rec.Body.String()
			if !strings.Contains(body, "Source of this proposal: <strong>keyword matcher</strong>") {
				t.Error("the Review page does not name the keyword matcher as the source")
			}
			if !strings.Contains(body, "The LLM gave no proposal") || !strings.Contains(body, tt.wantReason) {
				t.Errorf("the Review page does not give the reason %q", tt.wantReason)
			}
			// The page is usable: the matcher's skills are there, ticked.
			for _, name := range []string{"Golang", "PostgreSQL", "Docker"} {
				if row := proposalRow(t, body, name); !strings.Contains(row, "checked") {
					t.Errorf("%s is not proposed after the failure", name)
				}
			}
			if strings.Contains(body, "added by the LLM") || section(body, "contrast") != "" {
				t.Error("the page credits the LLM although it failed")
			}
			if elapsed > 2*time.Second {
				t.Errorf("the page took %v; the LLM timeout is %v", elapsed, llmTimeout)
			}
			if strings.Contains(logs.String(), "backend role") || strings.Contains(logs.String(), "test-key") {
				t.Error("the log contains the goal text or the key")
			}

			// And it can be confirmed like any other proposal.
			form := reviewForm(t, "stack", "Move to a Go team", [2]string{"Golang", "working"}, [2]string{"Docker", "working"})
			if rec := postForm(t, h, "/users/php-developer/goal", form); rec.Code != http.StatusSeeOther {
				t.Errorf("confirming after the failure: status = %d, want %d", rec.Code, http.StatusSeeOther)
			}
		})
	}
}

func TestATimedOutLLMCallIsLoggedAsATimeout(t *testing.T) {
	var logs bytes.Buffer
	h := newTestHandlerWithLLM(t, filepath.Join(t.TempDir(), "data.json"),
		llmAt(t, &logs, 100*time.Millisecond, stall))

	postForm(t, h, "/users/php-developer/goal/proposal", url.Values{"text": {demoSentence}})

	if out := logs.String(); !strings.Contains(out, "outcome=timeout") || strings.Contains(out, "level=ERROR") {
		t.Errorf("want one informational log line with outcome=timeout, got:\n%s", out)
	}
}

func TestLLMFailureIsNamedEvenWhenTheMatcherFindsNothing(t *testing.T) {
	tests := []struct {
		name       string
		reason     mapping.Failure
		wantReason string
	}{
		{"the provider answers with an error", mapping.FailureStatus, "answered with an error"},
		{"the key is rejected", mapping.FailureAuth, "rejected the API key"},
		{"the LLM has no suggestions", mapping.FailureNoSuggestions, "found nothing in your text"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandlerWithLLM(t, filepath.Join(t.TempDir(), "data.json"), mapping.Disabled(tt.reason))

			rec := postForm(t, h, "/users/new-user/goal/proposal", url.Values{"text": {"I want to become a data engineer"}})

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			body := rec.Body.String()
			if !strings.Contains(body, "The LLM gave no proposal") || !strings.Contains(body, tt.wantReason) {
				t.Errorf("the Goal page does not give the reason %q", tt.wantReason)
			}
			if !strings.Contains(body, "The keyword matcher found no skills") || !strings.Contains(body, "catalogue") {
				t.Error("the Goal page does not say that the matcher found nothing and point to the catalogue")
			}
		})
	}
}
