package web

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/catalogue"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/mapping"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/store"
)

// newTestHandler builds the handler the way the service does, on a data
// file at path, with the LLM switched off.
func newTestHandler(t *testing.T, path string) http.Handler {
	t.Helper()
	return newTestHandlerWithLLM(t, path, mapping.Disabled(mapping.FailureOff))
}

// newTestHandlerWithLLM is newTestHandler with llm in the LLM's place.
func newTestHandlerWithLLM(t *testing.T, path string, llm mapping.Mapper) http.Handler {
	t.Helper()
	st, err := store.Open(context.Background(), path)
	if err != nil {
		t.Fatalf("store.Open() error = %v", err)
	}
	return newTestServer(t, st, llm, io.Discard).Handler()
}

// newTestServer wires a Server from the kit's skill graph, the built-in
// catalogue and the given store and LLM.
func newTestServer(t *testing.T, st Store, llm mapping.Mapper, logs io.Writer) *Server {
	t.Helper()
	graph := testGraph(t)
	cat, err := catalogue.Load(graph)
	if err != nil {
		t.Fatalf("catalogue.Load() error = %v", err)
	}
	matcher, err := mapping.NewMatcher(graph)
	if err != nil {
		t.Fatalf("mapping.NewMatcher() error = %v", err)
	}
	// Every mode asks the same stand-in; the tests of the demo controls
	// build their own switch.
	mappers := make(map[mapping.Mode]mapping.Mapper)
	for _, m := range mapping.Modes() {
		mappers[m] = llm
	}
	sw, err := mapping.NewSwitch(mapping.ModeOff, mappers)
	if err != nil {
		t.Fatalf("mapping.NewSwitch() error = %v", err)
	}
	srv, err := New(Deps{
		Graph:     graph,
		Catalogue: cat,
		Store:     st,
		Mapper:    mapping.NewChain(sw, matcher),
		LLM:       sw,
		LLMStatus: func(m mapping.Mode) string { return m.Label() },
		Log:       slog.New(slog.NewTextHandler(logs, nil)),
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return srv
}

// testGraph loads the skill graph of the challenge kit.
func testGraph(t *testing.T) *skill.Graph {
	t.Helper()
	f, err := os.Open(filepath.Join("..", "..", "skills.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	g, err := skill.Parse(f)
	if err != nil {
		t.Fatalf("skill.Parse() error = %v", err)
	}
	return g
}

func get(t *testing.T, h http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestUsersPageListsDemoUsers(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	rec := get(t, h, "/")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", ct)
	}
	body := rec.Body.String()
	for _, label := range []string{"New user", "PHP developer", "Junior frontend developer"} {
		if !strings.Contains(body, label) {
			t.Errorf("page does not list %q", label)
		}
	}
}

func TestUsersSurviveARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	first := get(t, newTestHandler(t, path), "/").Body.String()

	// A second handler on the same file stands in for a restarted service.
	second := get(t, newTestHandler(t, path), "/").Body.String()

	if first != second {
		t.Error("the Users page changed after a restart on the same data file")
	}
}

func TestRoutes(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
	tests := []struct {
		name   string
		method string
		target string
		want   int
	}{
		{name: "users page", method: http.MethodGet, target: "/", want: http.StatusOK},
		{name: "stylesheet", method: http.MethodGet, target: "/static/style.css", want: http.StatusOK},
		{name: "unknown page", method: http.MethodGet, target: "/no-such-page", want: http.StatusNotFound},
		{name: "wrong method", method: http.MethodPost, target: "/", want: http.StatusMethodNotAllowed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.target, nil))
			if rec.Code != tt.want {
				t.Errorf("%s %s: status = %d, want %d", tt.method, tt.target, rec.Code, tt.want)
			}
		})
	}
}

// failingStore is a Store whose disk is broken.
type failingStore struct{}

var errDisk = errors.New("disk on fire")

func (failingStore) Users(context.Context) ([]store.User, error) { return nil, errDisk }

func (failingStore) User(context.Context, string) (store.User, error) {
	return store.User{}, errDisk
}

func (failingStore) UpdateUser(context.Context, string, func(*store.User) error) error {
	return errDisk
}

func TestStoreFailureIsLoggedOnceAndHidden(t *testing.T) {
	var logs bytes.Buffer
	srv := newTestServer(t, failingStore{}, mapping.Disabled(mapping.FailureOff), &logs)

	for _, target := range []string{"/", "/users/php-developer/profile"} {
		logs.Reset()
		rec := get(t, srv.Handler(), target)

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("GET %s: status = %d, want %d", target, rec.Code, http.StatusInternalServerError)
		}
		if strings.Contains(rec.Body.String(), "disk on fire") {
			t.Errorf("GET %s: the error page shows the internal error", target)
		}
		if got := strings.Count(logs.String(), "disk on fire"); got != 1 {
			t.Errorf("GET %s: the error was logged %d times, want once", target, got)
		}
	}
}
