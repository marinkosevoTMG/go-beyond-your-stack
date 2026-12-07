package mapping

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"
)

func TestChainUsesTheLLMAndShowsWhatKeywordsAloneFind(t *testing.T) {
	g := kitGraph(t)
	matcher, err := NewMatcher(g)
	if err != nil {
		t.Fatal(err)
	}
	// The model proposes Golang, REST API and Git; the text names only Go.
	llm := provider(t, g, io.Discard, respond(completion(t, answer(t, "role", "Backend developer",
		[2]any{id(t, g, "Golang"), "advanced"}, [2]any{id(t, g, "REST API"), "working"}, [2]any{id(t, g, "Git"), "basic"}))))
	chain := NewChain(llm, matcher)

	p, err := chain.Map(context.Background(), goalText)

	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}
	if p.Source != SourceLLM || p.FallbackReason != "" || len(p.Requirements) != 3 {
		t.Errorf("proposal = %+v, want the LLM's three skills and no fallback", p)
	}
	if len(p.MatcherFound) != 1 || p.MatcherFound[0] != id(t, g, "Golang") {
		t.Errorf("MatcherFound = %v, want only Golang", p.MatcherFound)
	}
}

func TestChainFallsBackToTheMatcherWithAReason(t *testing.T) {
	g := kitGraph(t)
	matcher, err := NewMatcher(g)
	if err != nil {
		t.Fatal(err)
	}
	llm := provider(t, g, io.Discard, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	chain := NewChain(llm, matcher)

	p, err := chain.Map(context.Background(), goalText)

	if err != nil {
		t.Fatalf("Map() error = %v: the chain must not pass an LLM failure on", err)
	}
	if p.Source != SourceMatcher || p.FallbackReason != FailureStatus {
		t.Errorf("source %q, reason %q; want the matcher and %q", p.Source, p.FallbackReason, FailureStatus)
	}
	if len(p.Requirements) != 1 || p.Requirements[0].Skill != id(t, g, "Golang") {
		t.Errorf("requirements = %v, want what the matcher finds: Golang", p.Requirements)
	}
	if p.MatcherFound != nil {
		t.Error("MatcherFound is set although the matcher is the source")
	}
}

func TestChainWithoutAnLLMSaysWhy(t *testing.T) {
	g := kitGraph(t)
	matcher, err := NewMatcher(g)
	if err != nil {
		t.Fatal(err)
	}
	for _, reason := range []Failure{FailureOff, FailureNoKey, FailureNoModel} {
		chain := NewChain(Disabled(reason), matcher)
		p, err := chain.Map(context.Background(), goalText)
		if err != nil {
			t.Fatalf("Map() error = %v", err)
		}
		if p.Source != SourceMatcher || p.FallbackReason != reason {
			t.Errorf("source %q, reason %q; want the matcher and %q", p.Source, p.FallbackReason, reason)
		}
	}
}

func TestChainStopsWhenTheRequestIsCancelled(t *testing.T) {
	g := kitGraph(t)
	matcher, err := NewMatcher(g)
	if err != nil {
		t.Fatal(err)
	}
	chain := NewChain(Disabled(FailureOff), matcher)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := chain.Map(ctx, goalText); !errors.Is(err, context.Canceled) {
		t.Errorf("Map() error = %v, want context.Canceled", err)
	}
}

func TestEveryFailureHasAMessage(t *testing.T) {
	for _, f := range Failures() {
		if f.Message() == "" || f.Message() == string(f) {
			t.Errorf("failure %q has no message for users", f)
		}
	}
}
