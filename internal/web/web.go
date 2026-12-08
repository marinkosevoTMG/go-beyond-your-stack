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
	"net/url"
	"strings"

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
	// inSection reports whether the request path belongs to one of a
	// user's sections, so the navigation can mark the current one.
	"inSection": func(path, section string) bool {
		return strings.Contains(path, "/"+section)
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
	// LLM switches what stands in the LLM's place while the service runs.
	LLM LLMSwitch
	// LLMStatus describes the state of the LLM in the given mode for the
	// line shown on every page, for example "on, model x".
	LLMStatus func(mapping.Mode) string
	Log       *slog.Logger
}

// LLMSwitch is what the demo controls need: to read and to change what
// stands in the LLM's place.
type LLMSwitch interface {
	Mode() mapping.Mode
	SetMode(mapping.Mode) error
}

// demoControls is the data of the strip shown on every page.
type demoControls struct {
	Mode   mapping.Mode
	Status string
	Modes  []mapping.Mode
}

// Server holds what the handlers need. Build one with New.
type Server struct {
	graph     *skill.Graph
	catalogue *catalogue.Catalogue
	store     Store
	mapper    GoalMapper
	llm       LLMSwitch
	log       *slog.Logger
	pages     map[string]*template.Template
	static    http.Handler
}

// New parses the templates and returns a Server ready to serve.
func New(d Deps) (*Server, error) {
	funcs := template.FuncMap{
		// demoControls is a function, not page data, because the strip
		// is on every page and always shows the mode of this moment.
		"demoControls": func() demoControls {
			mode := d.LLM.Mode()
			return demoControls{Mode: mode, Status: d.LLMStatus(mode), Modes: mapping.Modes()}
		},
	}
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
		llm:       d.LLM,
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
	mux.HandleFunc("POST /demo/llm-mode", s.handleSetLLMMode)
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

// handleSetLLMMode is the demo control: it changes what stands in the
// LLM's place for every goal submitted afterwards. There is no sign-in,
// so it is open to every visitor, and the strip on the page says so.
func (s *Server) handleSetLLMMode(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	mode, err := mapping.ParseMode(r.PostFormValue("mode"))
	if err == nil {
		err = s.llm.SetMode(mode)
	}
	if err != nil {
		s.render(w, r, http.StatusUnprocessableEntity, "error", errorPage{
			Title:   "Unknown LLM mode",
			Message: "Choose a mode from the list in the demo controls.",
		})
		return
	}
	s.log.InfoContext(r.Context(), "llm mode changed", "mode", string(mode))
	http.Redirect(w, r, localPath(r.PostFormValue("back")), http.StatusSeeOther)
}

// localPath returns path if it is a path on this site, and "/" otherwise,
// so that a form cannot send the browser somewhere else.
func localPath(path string) string {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.Contains(path, "\\") {
		return "/"
	}
	// A browser drops tabs and line breaks from an address, which can
	// turn a harmless-looking path into one that names another site.
	if u, err := url.Parse(path); err != nil || u.Host != "" || u.Scheme != "" {
		return "/"
	}
	return path
}

// notFound shows the error page with a 404 status.
func (s *Server) notFound(w http.ResponseWriter, r *http.Request, message string) {
	s.render(w, r, http.StatusNotFound, "error", errorPage{Title: "Not found", Message: message})
}

// pagePath returns the path of a page a browser can ask for again. A
// page shown in answer to a form, such as the Review page, has the path
// of the form; the page it belongs to is the user's section.
func pagePath(r *http.Request) string {
	path := r.URL.Path
	if r.Method == http.MethodGet {
		return path
	}
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if len(parts) < 3 || parts[0] != "users" {
		return "/"
	}
	return "/" + strings.Join(parts[:3], "/")
}

// view is what every template gets: the page's own data and the path the
// demo controls return to.
type view struct {
	Page any
	Path string
}

// render executes a page into a buffer first, so that a template failure
// never sends half a page.
func (s *Server) render(w http.ResponseWriter, r *http.Request, status int, page string, data any) {
	var buf bytes.Buffer
	if err := s.pages[page].ExecuteTemplate(&buf, "base", view{Page: data, Path: pagePath(r)}); err != nil {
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
