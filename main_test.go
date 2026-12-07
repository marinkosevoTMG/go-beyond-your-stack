package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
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
		llmTimeout:  15 * time.Second,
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
				c.llmOn, c.llmKey, c.llmModel = true, "k", "vendor/m"
				c.llmEndpoint, c.llmTimeout = "http://localhost:1/x", 3*time.Second
			},
		},
		{name: "LLM explicitly off", env: map[string]string{"LEARNPATH_LLM": "off"}, want: func(*config) {}},
		{name: "unknown LLM mode", env: map[string]string{"LEARNPATH_LLM": "maybe"}, wantErr: "LEARNPATH_LLM must be on or off"},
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
		{name: "off", cfg: config{}, wantStatus: "off", wantReason: mapping.FailureOff},
		{name: "on without a key", cfg: config{llmOn: true, llmModel: "vendor/m"}, wantStatus: "not available: the LLM is switched on, but no API key is set", wantReason: mapping.FailureNoKey},
		{name: "on without a model", cfg: config{llmOn: true, llmKey: "k"}, wantStatus: "not available: the LLM is switched on, but no model is set", wantReason: mapping.FailureNoModel},
		{name: "on", cfg: config{llmOn: true, llmKey: "k", llmModel: "vendor/m", llmTimeout: time.Second}, wantStatus: "on, model vendor/m"},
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

func TestServeAnswersAndShutsDownCleanly(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h, err := newHandler(context.Background(), config{dataFile: filepath.Join(t.TempDir(), "data.json")}, log)
	if err != nil {
		t.Fatalf("newHandler() error = %v", err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, ln, h, log) }()

	resp, err := http.Get("http://" + ln.Addr().String() + "/")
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

	cancel() // what an interrupt does
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("serve() error = %v, want nil after a clean shutdown", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("serve() did not return after the context was cancelled")
	}
}
