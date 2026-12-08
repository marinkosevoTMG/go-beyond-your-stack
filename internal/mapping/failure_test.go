package mapping

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// hang holds a request until the caller gives up. The body is read first:
// the server only notices that a client has gone once it has done so.
func hang(_ http.ResponseWriter, r *http.Request) {
	_, _ = io.Copy(io.Discard, r.Body)
	<-r.Context().Done()
}

// status answers with an HTTP error status.
func status(code int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":{"code":`+http.StatusText(code)+`}}`, code)
	}
}

func TestLLMFailures(t *testing.T) {
	g := kitGraph(t)
	git := int(id(t, g, "Git"))

	tests := []struct {
		name    string
		handler http.HandlerFunc
		want    Failure
	}{
		// The call itself.
		{name: "no answer in time", handler: hang, want: FailureTimeout},
		{
			name: "answer starts, then stalls",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, `{"choices":[`)
				w.(http.Flusher).Flush()
				hang(w, r)
			},
			want: FailureTimeout,
		},
		{name: "server error", handler: status(http.StatusInternalServerError), want: FailureStatus},
		{name: "invalid key", handler: status(http.StatusUnauthorized), want: FailureAuth},
		{name: "key not allowed", handler: status(http.StatusForbidden), want: FailureAuth},
		{name: "out of credits", handler: status(http.StatusPaymentRequired), want: FailureStatus},
		{name: "no provider supports the request", handler: status(http.StatusServiceUnavailable), want: FailureStatus},
		{name: "model is down", handler: status(http.StatusBadGateway), want: FailureStatus},
		{name: "rate limited", handler: status(http.StatusTooManyRequests), want: FailureRateLimit},

		// A 200 that carries an error.
		{name: "error body with status 200", handler: respond(`{"error":{"code":502,"message":"provider failed"}}`), want: FailureErrorBody},
		{
			name:    "error inside the choice",
			handler: respond(`{"choices":[{"finish_reason":"error","error":{"code":500,"message":"x"},"message":{"content":"{\"kind\":"}}]}`),
			want:    FailureErrorBody,
		},
		{
			name:    "finish reason error without an error object",
			handler: respond(`{"choices":[{"finish_reason":"error","message":{"content":""}}]}`),
			want:    FailureErrorBody,
		},

		// A response that cannot be read.
		{name: "response is not JSON", handler: respond(`<html>Bad gateway</html>`), want: FailureUnparsable},
		{name: "response is empty", handler: respond(``), want: FailureUnparsable},
		{name: "no choices", handler: respond(`{"choices":[]}`), want: FailureUnparsable},
		{name: "content is null", handler: respond(`{"choices":[{"finish_reason":"length","message":{"content":null}}]}`), want: FailureUnparsable},
		{name: "content is blank", handler: respond(completion(t, "  \n")), want: FailureUnparsable},
		{name: "content is prose", handler: respond(completion(t, "Sure! Here are the skills you need: Go, Docker.")), want: FailureUnparsable},
		{name: "content is cut off", handler: respond(completion(t, `{"kind":"role","label":"Backend","requirements":[{"skill_id":`)), want: FailureUnparsable},
		{
			name:    "response is larger than the cap",
			handler: respond(completion(t, answer(t, "role", strings.Repeat("x", maxResponseBytes), [2]any{git, "basic"}))),
			want:    FailureUnparsable,
		},

		// An answer with the wrong shape.
		{name: "a list instead of an object", handler: respond(completion(t, `[{"skill_id":1,"level":"basic"}]`)), want: FailureSchema},
		{name: "a field is missing", handler: respond(completion(t, `{"kind":"role","label":"Backend"}`)), want: FailureSchema},
		{name: "requirements is null", handler: respond(completion(t, `{"kind":"role","label":"Backend","requirements":null}`)), want: FailureSchema},
		{name: "a field has the wrong type", handler: respond(completion(t, answer(t, "role", "Backend", [2]any{"Git", "basic"}))), want: FailureSchema},
		{
			name:    "a field outside the schema",
			handler: respond(completion(t, `{"kind":"role","label":"Backend","requirements":[],"note":"extra"}`)),
			want:    FailureSchema,
		},

		// An answer with nothing usable in it.
		{name: "no requirements", handler: respond(completion(t, answer(t, "role", "Backend"))), want: FailureNoSuggestions},
		{
			name:    "every requirement is invalid",
			handler: respond(completion(t, answer(t, "role", "Backend", [2]any{99999, "basic"}, [2]any{git, "guru"}, [2]any{-1, "none"}))),
			want:    FailureNothingValid,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			srv := httptest.NewServer(tt.handler)
			defer srv.Close()
			llm, err := NewLLM(LLMConfig{Endpoint: srv.URL, APIKey: testKey, Model: testModel, Timeout: 150 * time.Millisecond},
				g, slog.New(slog.NewTextHandler(&logs, nil)))
			if err != nil {
				t.Fatalf("NewLLM() error = %v", err)
			}

			start := time.Now()
			p, err := llm.Map(context.Background(), goalText)
			elapsed := time.Since(start)

			var failure *FailureError
			if !errors.As(err, &failure) {
				t.Fatalf("Map() error = %v, want a *FailureError", err)
			}
			if failure.Reason != tt.want {
				t.Errorf("failure = %q, want %q (%v)", failure.Reason, tt.want, err)
			}
			if len(p.Requirements) != 0 {
				t.Errorf("a failed call returned requirements: %v", p.Requirements)
			}
			if elapsed > 2*time.Second {
				t.Errorf("Map() took %v with a timeout of 150ms", elapsed)
			}
			if out := logs.String(); !strings.Contains(out, "outcome="+string(tt.want)) || strings.Count(out, "\n") != 1 {
				t.Errorf("want one log line with outcome=%s, got:\n%s", tt.want, out)
			}
			if strings.Contains(logs.String(), testKey) || strings.Contains(logs.String(), "backend role") {
				t.Error("the log of a failed call contains the key or the goal text")
			}
		})
	}
}

func TestLLMFailsWhenTheServiceCannotBeReached(t *testing.T) {
	g := kitGraph(t)
	srv := httptest.NewServer(http.NotFoundHandler())
	endpoint := srv.URL
	srv.Close() // nothing listens there any more

	llm, err := NewLLM(LLMConfig{Endpoint: endpoint, APIKey: testKey, Model: testModel, Timeout: time.Second},
		g, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("NewLLM() error = %v", err)
	}

	_, err = llm.Map(context.Background(), goalText)

	var failure *FailureError
	if !errors.As(err, &failure) || failure.Reason != FailureTransport {
		t.Errorf("Map() error = %v, want failure %q", err, FailureTransport)
	}
}

func TestLLMMakesOneCallAndDoesNotRetry(t *testing.T) {
	g := kitGraph(t)
	calls := 0
	llm := provider(t, g, io.Discard, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		http.Error(w, "busy", http.StatusServiceUnavailable)
	})

	if _, err := llm.Map(context.Background(), goalText); err == nil {
		t.Fatal("Map() error = nil for a failing provider")
	}
	if calls != 1 {
		t.Errorf("the provider was called %d times, want exactly 1", calls)
	}
}

func TestEveryFailureFallsBackToTheMatcher(t *testing.T) {
	g := kitGraph(t)
	matcher, err := NewMatcher(g)
	if err != nil {
		t.Fatal(err)
	}
	for _, reason := range Failures() {
		t.Run(string(reason), func(t *testing.T) {
			chain := NewChain(Disabled(reason), matcher)
			p, err := chain.Map(context.Background(), goalText)
			if err != nil {
				t.Fatalf("Map() error = %v", err)
			}
			if p.Source != SourceMatcher || p.FallbackReason != reason || len(p.Requirements) == 0 {
				t.Errorf("proposal = %+v, want the matcher's skills with reason %q", p, reason)
			}
		})
	}
}

func TestLLMLogsTheStatusOfARefusedCall(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		want    string
		absent  string
	}{
		{name: "the key is rejected", handler: status(http.StatusUnauthorized), want: "http_status=401"},
		{name: "the provider is down", handler: status(http.StatusBadGateway), want: "http_status=502"},
		{name: "the answer is prose", handler: respond(completion(t, "Sure, here are some skills.")), absent: "http_status"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			srv := httptest.NewServer(tt.handler)
			defer srv.Close()
			llm, err := NewLLM(LLMConfig{Endpoint: srv.URL, APIKey: testKey, Model: testModel, Timeout: time.Second},
				kitGraph(t), slog.New(slog.NewTextHandler(&logs, nil)))
			if err != nil {
				t.Fatalf("NewLLM() error = %v", err)
			}
			if _, err := llm.Map(context.Background(), goalText); err == nil {
				t.Fatal("Map() error = nil, want a failure")
			}
			out := logs.String()
			if tt.want != "" && !strings.Contains(out, tt.want) {
				t.Errorf("the log line does not have %s:\n%s", tt.want, out)
			}
			if tt.absent != "" && strings.Contains(out, tt.absent) {
				t.Errorf("the log line has %s though the provider answered:\n%s", tt.absent, out)
			}
		})
	}
}
