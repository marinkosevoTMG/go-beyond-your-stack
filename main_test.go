package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/mapping"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/store"
)

func TestEmbeddedSkillGraphIsValid(t *testing.T) {
	g, err := skill.Parse(bytes.NewReader(skillsJSON))
	if err != nil {
		t.Fatalf("the embedded skill graph is invalid: %v", err)
	}
	if got, want := g.Len(), 100; got != want {
		t.Errorf("Len() = %d, want %d", got, want)
	}
}

func TestDemoUsersHoldOnlySkillsOfTheGraph(t *testing.T) {
	g, err := skill.Parse(bytes.NewReader(skillsJSON))
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range store.DemoUsers() {
		for _, h := range u.Profile.Held {
			if _, ok := g.Lookup(h.Skill); !ok {
				t.Errorf("demo user %q holds skill %d, which is not in the graph", u.Label, h.Skill)
			}
		}
		if u.Goal != nil {
			if err := u.Goal.Validate(g); err != nil {
				t.Errorf("demo user %q has an invalid goal: %v", u.Label, err)
			}
		}
	}
}

func TestConfigFromEnv(t *testing.T) {
	defaults := config{
		addr:        "localhost:8080",
		dataFile:    "learnpath-data.json",
		llmEndpoint: "https://openrouter.ai/api/v1/chat/completions",
		llmMode:     mapping.ModeOff,
		llmTimeout:  10 * time.Second,
	}
	tests := []struct {
		name    string
		env     map[string]string
		want    func(c *config) // changes to the defaults
		wantErr string
	}{
		{name: "defaults: no key needed, LLM off", want: func(*config) {}},
		{
			name: "address and data file",
			env:  map[string]string{"LEARNPATH_ADDR": "localhost:9000", "LEARNPATH_DATA": "other.json"},
			want: func(c *config) { c.addr, c.dataFile = "localhost:9000", "other.json" },
		},
		{
			name: "LLM on with key, model, endpoint and timeout",
			env: map[string]string{
				"LEARNPATH_LLM": "on", "OPENROUTER_API_KEY": "k", "LEARNPATH_LLM_MODEL": "vendor/m",
				"LEARNPATH_LLM_URL": "http://localhost:1/x", "LEARNPATH_LLM_TIMEOUT": "3s",
			},
			want: func(c *config) {
				c.llmMode, c.llmKey, c.llmModel = mapping.ModeOn, "k", "vendor/m"
				c.llmEndpoint, c.llmTimeout = "http://localhost:1/x", 3*time.Second
			},
		},
		{name: "LLM explicitly off", env: map[string]string{"LEARNPATH_LLM": "off"}, want: func(*config) {}},
		{
			name: "starting in a fail mode",
			env:  map[string]string{"LEARNPATH_LLM": "fail-timeout"},
			want: func(c *config) { c.llmMode = mapping.ModeFailTimeout },
		},
		{name: "unknown LLM mode", env: map[string]string{"LEARNPATH_LLM": "maybe"}, wantErr: "LEARNPATH_LLM must be one of"},
		{name: "timeout that is not a duration", env: map[string]string{"LEARNPATH_LLM_TIMEOUT": "soon"}, wantErr: "LEARNPATH_LLM_TIMEOUT"},
		{name: "timeout of zero", env: map[string]string{"LEARNPATH_LLM_TIMEOUT": "0s"}, wantErr: "LEARNPATH_LLM_TIMEOUT"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := configFromEnv(func(key string) string { return tt.env[key] })
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("configFromEnv() error = %v, want one containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("configFromEnv() error = %v", err)
			}
			want := defaults
			tt.want(&want)
			if got != want {
				t.Errorf("configFromEnv() = %+v, want %+v", got, want)
			}
		})
	}
}

func TestNewLLMSaysWhyTheLLMIsNotUsed(t *testing.T) {
	g, err := skill.Parse(bytes.NewReader(skillsJSON))
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	tests := []struct {
		name       string
		cfg        config
		wantStatus string
		wantReason mapping.Failure // empty: the real LLM mapper is returned
	}{
		{name: "without a key", cfg: config{llmModel: "vendor/m"}, wantStatus: "not available: the LLM is switched on, but no API key is set", wantReason: mapping.FailureNoKey},
		{name: "without a model", cfg: config{llmKey: "k"}, wantStatus: "not available: the LLM is switched on, but no model is set", wantReason: mapping.FailureNoModel},
		{name: "with key and model", cfg: config{llmKey: "k", llmModel: "vendor/m", llmTimeout: time.Second}, wantStatus: "on, model vendor/m"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			llm, status, err := newLLM(tt.cfg, g, log)
			if err != nil {
				t.Fatalf("newLLM() error = %v", err)
			}
			if status != tt.wantStatus {
				t.Errorf("status = %q, want %q", status, tt.wantStatus)
			}
			if tt.wantReason == "" {
				if _, ok := llm.(*mapping.LLM); !ok {
					t.Errorf("newLLM() returned %T, want the real LLM mapper", llm)
				}
				return
			}
			_, err = llm.Map(context.Background(), "Docker")
			var failure *mapping.FailureError
			if !errors.As(err, &failure) || failure.Reason != tt.wantReason {
				t.Errorf("Map() error = %v, want failure %q", err, tt.wantReason)
			}
		})
	}
}

// startService runs the whole service on a free local port, the way run
// does, and returns its address. It stops when the test ends.
func startService(t *testing.T, cfg config) (baseURL string, stop func() error) {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	baseURL = "http://" + ln.Addr().String()
	cfg.dataFile = filepath.Join(t.TempDir(), "data.json")
	h, err := newHandler(context.Background(), cfg, baseURL, log)
	if err != nil {
		t.Fatalf("newHandler() error = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, ln, h, log) }()
	stopped := false
	stop = func() error {
		stopped = true
		cancel() // what an interrupt does
		select {
		case err := <-done:
			return err
		case <-time.After(5 * time.Second):
			return errors.New("serve() did not return after the context was cancelled")
		}
	}
	t.Cleanup(func() {
		if !stopped {
			_ = stop()
		}
	})
	return baseURL, stop
}

func TestServeAnswersAndShutsDownCleanly(t *testing.T) {
	baseURL, stop := startService(t, config{llmMode: mapping.ModeOff, llmTimeout: time.Second})

	resp, err := http.Get(baseURL + "/")
	if err != nil {
		t.Fatalf("GET / error = %v", err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "PHP developer") {
		t.Errorf("GET / = %d, body lists the demo users: %t", resp.StatusCode, strings.Contains(string(body), "PHP developer"))
	}

	if err := stop(); err != nil {
		t.Errorf("serve() error = %v, want nil after a clean shutdown", err)
	}
}

// TestFailModesRunTheRealClientAgainstTheStandIn switches the running
// service through its fail modes with the demo controls. Each must end
// the way the matching real failure does: the keyword matcher's proposal,
// with the reason.
func TestFailModesRunTheRealClientAgainstTheStandIn(t *testing.T) {
	const llmTimeout = 300 * time.Millisecond
	baseURL, _ := startService(t, config{llmMode: mapping.ModeOff, llmTimeout: llmTimeout})

	post := func(path string, form url.Values) string {
		t.Helper()
		resp, err := http.PostForm(baseURL+path, form)
		if err != nil {
			t.Fatalf("POST %s error = %v", path, err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("POST %s: status = %d; body: %s", path, resp.StatusCode, body)
		}
		return string(body)
	}

	tests := []struct {
		mode       mapping.Mode
		wantReason string
	}{
		{mapping.ModeFailStatus, "the LLM service answered with an error"},
		{mapping.ModeFailTimeout, "the LLM did not answer in time"},
		{mapping.ModeFailGarbage, "the LLM&#39;s answer could not be read"},
		{mapping.ModeOn, "no API key is set"}, // this test sets no key
		{mapping.ModeOff, "the LLM is switched off"},
	}
	for _, tt := range tests {
		t.Run(string(tt.mode), func(t *testing.T) {
			// The demo control redirects back to the page it was used on.
			page := post("/demo/llm-mode", url.Values{"mode": {string(tt.mode)}, "back": {"/users/php-developer/goal"}})
			if !strings.Contains(page, `<button name="mode" value="`+string(tt.mode)+`" aria-pressed="true">`) {
				t.Fatalf("the demo controls do not show mode %q as current", tt.mode)
			}

			start := time.Now()
			review := post("/users/php-developer/goal/proposal",
				url.Values{"text": {"A backend role on a Go team, with Postgres and Docker"}})
			elapsed := time.Since(start)

			if !strings.Contains(review, "Source of this proposal: <strong>keyword matcher</strong>") {
				t.Error("the Review page does not name the keyword matcher as the source")
			}
			if !strings.Contains(review, tt.wantReason) {
				t.Errorf("the Review page does not give the reason %q", tt.wantReason)
			}
			for _, name := range []string{"Golang", "PostgreSQL", "Docker"} {
				if !strings.Contains(review, `<th scope="row">`+name) {
					t.Errorf("%s is not proposed", name)
				}
			}
			if tt.mode == mapping.ModeFailTimeout && elapsed < llmTimeout {
				t.Errorf("the timeout mode answered after %v, before the timeout of %v: the call was not made", elapsed, llmTimeout)
			}
			if elapsed > llmTimeout+3*time.Second {
				t.Errorf("the page took %v with an LLM timeout of %v", elapsed, llmTimeout)
			}
		})
	}
}
