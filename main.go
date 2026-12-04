// Command go-beyond-your-stack serves the learning paths user interface.
package main

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/catalogue"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/mapping"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/store"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/web"
)

// skillsJSON is the skill graph from the challenge kit, built into the binary.
//
//go:embed skills.json
var skillsJSON []byte

// shutdownTimeout is how long in-flight requests get to finish after an
// interrupt.
const shutdownTimeout = 5 * time.Second

func main() {
	// An interrupt cancels ctx, which starts a clean shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(ctx, configFromEnv(os.Getenv), log); err != nil {
		log.Error("stopped", "err", err)
		os.Exit(1)
	}
}

// config holds the settings read from the environment.
type config struct {
	addr     string
	dataFile string
}

// configFromEnv reads the settings, falling back to defaults that work on
// a developer's machine. It takes the lookup function so tests can supply
// their own environment.
func configFromEnv(getenv func(string) string) config {
	cfg := config{addr: "localhost:8080", dataFile: "learnpath-data.json"}
	if v := getenv("LEARNPATH_ADDR"); v != "" {
		cfg.addr = v
	}
	if v := getenv("LEARNPATH_DATA"); v != "" {
		cfg.dataFile = v
	}
	return cfg
}

func run(ctx context.Context, cfg config, log *slog.Logger) error {
	h, err := newHandler(ctx, cfg.dataFile, log)
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", cfg.addr)
	if err != nil {
		return fmt.Errorf("listening on %s: %w", cfg.addr, err)
	}
	log.Info("serving", "url", "http://"+ln.Addr().String(), "data_file", cfg.dataFile)
	return serve(ctx, ln, h, log)
}

// newHandler checks the skill graph, opens the store and wires them to
// the user interface.
func newHandler(ctx context.Context, dataFile string, log *slog.Logger) (http.Handler, error) {
	graph, err := skill.Parse(bytes.NewReader(skillsJSON))
	if err != nil {
		return nil, fmt.Errorf("loading skill graph: %w", err)
	}
	log.Info("skill graph loaded", "skills", graph.Len())

	cat, err := catalogue.Load(graph)
	if err != nil {
		return nil, fmt.Errorf("loading catalogue: %w", err)
	}

	matcher, err := mapping.NewMatcher(graph)
	if err != nil {
		return nil, fmt.Errorf("building keyword matcher: %w", err)
	}

	st, err := store.Open(ctx, dataFile)
	if err != nil {
		return nil, fmt.Errorf("opening store: %w", err)
	}
	srv, err := web.New(graph, cat, st, matcher, log)
	if err != nil {
		return nil, fmt.Errorf("building user interface: %w", err)
	}
	return srv.Handler(), nil
}

// serve answers requests on ln until ctx is cancelled, then lets in-flight
// requests finish.
func serve(ctx context.Context, ln net.Listener, h http.Handler, log *slog.Logger) error {
	srv := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()

	select {
	case err := <-serveErr:
		return fmt.Errorf("serving: %w", err)
	case <-ctx.Done():
	}

	log.Info("shutting down")
	// ctx is already cancelled, so the shutdown gets its own deadline.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutting down: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serving: %w", err)
	}
	return nil
}
