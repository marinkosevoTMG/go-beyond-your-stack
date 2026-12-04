package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	tests := []struct {
		name string
		env  map[string]string
		want config
	}{
		{
			name: "defaults",
			env:  nil,
			want: config{addr: "localhost:8080", dataFile: "learnpath-data.json"},
		},
		{
			name: "overrides",
			env:  map[string]string{"LEARNPATH_ADDR": "localhost:9000", "LEARNPATH_DATA": "/tmp/x.json"},
			want: config{addr: "localhost:9000", dataFile: "/tmp/x.json"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := configFromEnv(func(key string) string { return tt.env[key] })
			if got != tt.want {
				t.Errorf("configFromEnv() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestServeAnswersAndShutsDownCleanly(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h, err := newHandler(context.Background(), filepath.Join(t.TempDir(), "data.json"), log)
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
