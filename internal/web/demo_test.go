package web

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/catalogue"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/mapping"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/store"
)

// newSwitchedHandler builds a handler whose modes fail in different ways,
// so a test can see which mode a goal submission used.
func newSwitchedHandler(t *testing.T, start mapping.Mode) http.Handler {
	t.Helper()
	graph := testGraph(t)
	cat, err := catalogue.Load(graph)
	if err != nil {
		t.Fatal(err)
	}
	matcher, err := mapping.NewMatcher(graph)
	if err != nil {
		t.Fatal(err)
	}
	sw, err := mapping.NewSwitch(start, map[mapping.Mode]mapping.Mapper{
		mapping.ModeOff:         mapping.Disabled(mapping.FailureOff),
		mapping.ModeOn:          mapping.Disabled(mapping.FailureNoKey),
		mapping.ModeFailStatus:  mapping.Disabled(mapping.FailureStatus),
		mapping.ModeFailTimeout: mapping.Disabled(mapping.FailureTimeout),
		mapping.ModeFailGarbage: mapping.Disabled(mapping.FailureUnparsable),
	})
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "data.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv, err := New(Deps{
		Graph:     graph,
		Catalogue: cat,
		Store:     st,
		Mapper:    mapping.NewChain(sw, matcher),
		LLM:       sw,
		LLMStatus: func(m mapping.Mode) string { return "status of " + string(m) },
		Log:       slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	return srv.Handler()
}

func TestDemoControlsAreOnEveryPage(t *testing.T) {
	h := newSwitchedHandler(t, mapping.ModeFailStatus)
	for _, target := range []string{"/", "/users/new-user/profile", "/users/new-user/goal", "/users/new-user/gap", "/users/new-user/path", "/users/nobody/profile"} {
		strip := section(get(t, h, target).Body.String(), "demo-controls")
		if !strings.Contains(strip, "Demo controls") || !strings.Contains(strip, "LLM: status of fail-status") {
			t.Errorf("GET %s: the strip does not show the mode in effect", target)
		}
		if !strings.Contains(strip, `<button name="mode" value="fail-status" aria-pressed="true">`) {
			t.Errorf("GET %s: the current mode is not selected in the list", target)
		}
		for _, m := range mapping.Modes() {
			if !strings.Contains(strip, `<button name="mode" value="`+string(m)+`"`) {
				t.Errorf("GET %s: the strip does not offer mode %q", target, m)
			}
		}
		if !strings.Contains(strip, `name="back" value="`+target+`"`) {
			t.Errorf("GET %s: the strip does not return to this page", target)
		}
		if !strings.Contains(strip, "every visitor") {
			t.Errorf("GET %s: the strip does not say that it is open to every visitor", target)
		}
	}
}

func TestSwitchingTheModeTakesEffectOnTheNextSubmission(t *testing.T) {
	h := newSwitchedHandler(t, mapping.ModeOff)
	propose := func() string {
		return postForm(t, h, "/users/php-developer/goal/proposal", url.Values{"text": {demoSentence}}).Body.String()
	}
	if body := propose(); !strings.Contains(body, "the LLM is switched off") {
		t.Fatal("the starting mode is not in effect")
	}

	steps := []struct {
		mode       string
		wantReason string
	}{
		{"fail-status", "answered with an error"},
		{"fail-timeout", "did not answer in time"},
		{"fail-garbage", "could not be read"},
		{"on", "no API key is set"},
		{"off", "switched off"},
	}
	for _, step := range steps {
		rec := postForm(t, h, "/demo/llm-mode", url.Values{"mode": {step.mode}, "back": {"/users/php-developer/goal"}})
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/users/php-developer/goal" {
			t.Fatalf("switching to %s: status %d, redirect to %q", step.mode, rec.Code, rec.Header().Get("Location"))
		}
		if body := propose(); !strings.Contains(body, step.wantReason) {
			t.Errorf("after switching to %s the next submission does not say %q", step.mode, step.wantReason)
		}
		if strip := section(get(t, h, "/").Body.String(), "demo-controls"); !strings.Contains(strip, "status of "+step.mode) {
			t.Errorf("after switching to %s the strip still shows another mode", step.mode)
		}
	}
}

func TestUnknownModeIsRejected(t *testing.T) {
	h := newSwitchedHandler(t, mapping.ModeOn)
	rec := postForm(t, h, "/demo/llm-mode", url.Values{"mode": {"fail-everything"}, "back": {"/"}})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
	if strip := section(get(t, h, "/").Body.String(), "demo-controls"); !strings.Contains(strip, "status of on") {
		t.Error("a rejected mode changed the mode in effect")
	}
}

func TestDemoControlsOnlyReturnToThisSite(t *testing.T) {
	h := newSwitchedHandler(t, mapping.ModeOff)
	tests := []struct {
		back string
		want string
	}{
		{"/users/new-user/goal", "/users/new-user/goal"},
		{"", "/"},
		{"https://example.com/", "/"},
		{"//example.com/", "/"},
		{`/\example.com`, "/"},
		{"javascript:alert(1)", "/"},
		{"/\t/example.com", "/"},
		{"/\n/example.com", "/"},
	}
	for _, tt := range tests {
		rec := postForm(t, h, "/demo/llm-mode", url.Values{"mode": {"off"}, "back": {tt.back}})
		if got := rec.Header().Get("Location"); got != tt.want {
			t.Errorf("back %q: redirect to %q, want %q", tt.back, got, tt.want)
		}
	}
}

func TestPagePath(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		want   string
	}{
		{"a page that was asked for", http.MethodGet, "/users/new-user/gap", "/users/new-user/gap"},
		{"the list of users", http.MethodGet, "/", "/"},
		{"the Review page", http.MethodPost, "/users/new-user/goal/proposal", "/users/new-user/goal"},
		{"a refused goal", http.MethodPost, "/users/new-user/goal", "/users/new-user/goal"},
		{"a refused skill", http.MethodPost, "/users/new-user/profile/skills/12", "/users/new-user/profile"},
		{"a form outside the users", http.MethodPost, "/demo/llm-mode", "/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, tt.path, nil)
			if got := pagePath(r); got != tt.want {
				t.Errorf("pagePath(%s %s) = %q, want %q", tt.method, tt.path, got, tt.want)
			}
		})
	}
}
