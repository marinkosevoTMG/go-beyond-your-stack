// Package web serves the user interface: HTML pages rendered on the server.
package web

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/catalogue"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/mapping"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/profile"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/store"
)

//go:embed templates/*.html
var templateFiles embed.FS

//go:embed static
var staticFiles embed.FS

// pageNames lists the pages. Each has a template file of the same name
// that fills the blocks of the base template.
var pageNames = []string{"users", "profile", "goal", "review", "gap", "path", "error"}

// templateFuncs are the helpers the templates can call.
var templateFuncs = template.FuncMap{
	// rowData bundles what the shared requirement row needs, because a
	// template takes a single value.
	"rowData": func(row gapRow, levels []profile.Level, userID string) requirementRowData {
		return requirementRowData{Row: row, Levels: levels, UserID: userID}
	},
}

// requirementRowData is the data of one requirement row on the Gap page.
type requirementRowData struct {
	Row    gapRow
	Levels []profile.Level
	UserID string
}

// Store is what the web package needs from storage.
type Store interface {
	Users(ctx context.Context) ([]store.User, error)
	User(ctx context.Context, id string) (store.User, error)
	UpdateUser(ctx context.Context, id string, change func(*store.User) error) error
}

// GoalMapper turns a goal written in free text into a proposal.
type GoalMapper interface {
	Map(ctx context.Context, text string) (mapping.Proposal, error)
}

// Deps is what a Server is built from.
type Deps struct {
	Graph     *skill.Graph
	Catalogue *catalogue.Catalogue
	Store     Store
	Mapper    GoalMapper
	// LLMStatus describes the state of the LLM for the line shown on
	// every page, for example "off".
	LLMStatus func() string
	Log       *slog.Logger
}

// Server holds what the handlers need. Build one with New.
type Server struct {
	graph     *skill.Graph
	catalogue *catalogue.Catalogue
	store     Store
	mapper    GoalMapper
	log       *slog.Logger
	pages     map[string]*template.Template
	static    http.Handler
}

// New parses the templates and returns a Server ready to serve.
func New(d Deps) (*Server, error) {
	funcs := template.FuncMap{"llmStatus": d.LLMStatus}
	pages := make(map[string]*template.Template, len(pageNames))
	for _, name := range pageNames {
		t, err := template.New(name).Funcs(templateFuncs).Funcs(funcs).
			ParseFS(templateFiles, "templates/base.html", "templates/"+name+".html")
		if err != nil {
			return nil, fmt.Errorf("parsing template %q: %w", name, err)
		}
		pages[name] = t
	}

	static, err := fs.Sub(staticFiles, "static")
	if err != nil {
		return nil, fmt.Errorf("opening static files: %w", err)
	}

	return &Server{
		graph:     d.Graph,
		catalogue: d.Catalogue,
		store:     d.Store,
		mapper:    d.Mapper,
		log:       d.Log,
		pages:     pages,
		static:    http.StripPrefix("/static/", http.FileServerFS(static)),
	}, nil
}

// Handler returns the routes of the user interface.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleUsers)
	mux.HandleFunc("GET /users/{user}/profile", s.handleProfile)
	mux.HandleFunc("POST /users/{user}/profile/skills", s.handleAddHeld)
	mux.HandleFunc("POST /users/{user}/profile/skills/{skill}", s.handleEditHeld)
	mux.HandleFunc("POST /users/{user}/profile/skills/{skill}/remove", s.handleRemoveHeld)
	mux.HandleFunc("GET /users/{user}/goal", s.handleGoal)
	mux.HandleFunc("POST /users/{user}/goal/proposal", s.handleProposal)
	mux.HandleFunc("POST /users/{user}/goal", s.handleConfirmGoal)
	mux.HandleFunc("GET /users/{user}/gap", s.handleGap)
	mux.HandleFunc("POST /users/{user}/gap/skills", s.handleAddRequirement)
	mux.HandleFunc("POST /users/{user}/gap/skills/{skill}", s.handleRelevelRequirement)
	mux.HandleFunc("POST /users/{user}/gap/skills/{skill}/remove", s.handleRemoveRequirement)
	mux.HandleFunc("GET /users/{user}/path", s.handlePath)
	mux.HandleFunc("POST /users/{user}/path/steps/{skill}/done", s.handleStepDone)
	mux.HandleFunc("POST /users/{user}/path/change/dismiss", s.handleDismissChange)
	mux.Handle("GET /static/", s.static)
	return mux
}

// usersPage is the data of the Users page.
type usersPage struct {
	Title string
	Users []store.User
}

func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.store.Users(r.Context())
	if err != nil {
		s.serverError(w, r, fmt.Errorf("listing users: %w", err))
		return
	}
	s.render(w, r, http.StatusOK, "users", usersPage{Title: "Users", Users: users})
}

// errorPage is the data of the error page.
type errorPage struct {
	Title   string
	Message string
}

// serverError logs err and shows a page that gives no internal detail.
// It is the one place where an internal error is handled.
func (s *Server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	s.log.ErrorContext(r.Context(), "request failed",
		"method", r.Method, "path", r.URL.Path, "err", err)
	s.render(w, r, http.StatusInternalServerError, "error", errorPage{
		Title:   "Something went wrong",
		Message: "The page could not be shown. Please try again.",
	})
}

// notFound shows the error page with a 404 status.
func (s *Server) notFound(w http.ResponseWriter, r *http.Request, message string) {
	s.render(w, r, http.StatusNotFound, "error", errorPage{Title: "Not found", Message: message})
}

// render executes a page into a buffer first, so that a template failure
// never sends half a page.
func (s *Server) render(w http.ResponseWriter, r *http.Request, status int, page string, data any) {
	var buf bytes.Buffer
	if err := s.pages[page].ExecuteTemplate(&buf, "base", data); err != nil {
		s.log.ErrorContext(r.Context(), "rendering page", "page", page, "err", err)
		http.Error(w, "Something went wrong.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := buf.WriteTo(w); err != nil {
		// The client went away; there is nobody left to tell.
		s.log.DebugContext(r.Context(), "writing response", "err", err)
	}
}
