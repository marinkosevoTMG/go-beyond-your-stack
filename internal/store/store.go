// Package store keeps users in one JSON file.
package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/plan"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/profile"
)

// ErrUserNotFound is returned when no user has the given ID.
var ErrUserNotFound = errors.New("user not found")

// formatVersion is written to the data file, so that a later format can
// tell which one it is reading.
const formatVersion = 1

// User is one demo user. Users are labelled by what they are and carry
// no personal details.
type User struct {
	ID      string          `json:"id"`
	Label   string          `json:"label"`
	Profile profile.Profile `json:"profile"`
	// Goal is nil until the user confirms one.
	Goal *plan.Goal `json:"goal,omitempty"`
	// Previous is the goal as it was before its last change, kept so that
	// the change can be shown. It is nil when there was no change, or when
	// the user dismissed it.
	Previous *plan.Goal `json:"previous,omitempty"`
}

// clone returns a copy that shares no memory with u, so that callers
// cannot change the store's data by accident.
func (u User) clone() User {
	u.Profile.Held = slices.Clone(u.Profile.Held)
	u.Goal = cloneGoal(u.Goal)
	u.Previous = cloneGoal(u.Previous)
	return u
}

// cloneGoal returns a copy of g that shares no memory with it.
func cloneGoal(g *plan.Goal) *plan.Goal {
	if g == nil {
		return nil
	}
	c := *g
	c.Requirements = slices.Clone(g.Requirements)
	return &c
}

// SetGoal replaces the user's goal and remembers the one it replaces, so
// that the change can be shown. A first goal replaces nothing.
func (u *User) SetGoal(goal plan.Goal) {
	u.Previous = cloneGoal(u.Goal)
	u.Goal = &goal
}

// document is the layout of the data file.
type document struct {
	Version int    `json:"version"`
	Users   []User `json:"users"`
}

// Store holds the users in memory and writes every change to its file.
// It is safe for use by several goroutines.
type Store struct {
	path string

	mu  sync.Mutex // guards doc and writes to the file
	doc document
}

// Open reads the data file at path. If the file does not exist, Open
// creates it with the demo users.
func Open(ctx context.Context, path string) (*Store, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("opening store: %w", err)
	}
	s := &Store{path: path}

	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		s.doc = document{Version: formatVersion, Users: demoUsers()}
		if err := s.save(); err != nil {
			return nil, fmt.Errorf("creating data file: %w", err)
		}
		return s, nil
	case err != nil:
		return nil, fmt.Errorf("reading data file: %w", err)
	}

	if err := json.Unmarshal(data, &s.doc); err != nil {
		return nil, fmt.Errorf("decoding data file %s: %w", path, err)
	}
	if s.doc.Version != formatVersion {
		return nil, fmt.Errorf("data file %s has format version %d, this build reads version %d",
			path, s.doc.Version, formatVersion)
	}
	return s, nil
}

// Users returns all users in their stored order.
func (s *Store) Users(ctx context.Context) ([]User, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("listing users: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	users := make([]User, 0, len(s.doc.Users))
	for _, u := range s.doc.Users {
		users = append(users, u.clone())
	}
	return users, nil
}

// User returns the user with the given ID, or ErrUserNotFound.
func (s *Store) User(ctx context.Context, id string) (User, error) {
	if err := ctx.Err(); err != nil {
		return User{}, fmt.Errorf("reading user: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.index(id)
	if i < 0 {
		return User{}, fmt.Errorf("user %q: %w", id, ErrUserNotFound)
	}
	return s.doc.Users[i].clone(), nil
}

// UpdateUser applies change to the user with the given ID and saves the
// result. If change or the save fails, the stored user stays as it was.
func (s *Store) UpdateUser(ctx context.Context, id string, change func(*User) error) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("updating user: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.index(id)
	if i < 0 {
		return fmt.Errorf("user %q: %w", id, ErrUserNotFound)
	}

	// change works on a copy, so a failure leaves no half-applied edit.
	old := s.doc.Users[i]
	updated := old.clone()
	if err := change(&updated); err != nil {
		return err
	}
	s.doc.Users[i] = updated
	if err := s.save(); err != nil {
		s.doc.Users[i] = old
		return fmt.Errorf("saving user %q: %w", id, err)
	}
	return nil
}

// index returns the position of the user with the given ID, or -1.
// The caller holds s.mu.
func (s *Store) index(id string) int {
	return slices.IndexFunc(s.doc.Users, func(u User) bool { return u.ID == id })
}

// save writes the document to a temporary file next to the data file and
// renames it into place, so that a crash never leaves half a file.
// The caller holds s.mu, or is the only one with access to s.
func (s *Store) save() (err error) {
	data, err := json.MarshalIndent(s.doc, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding data: %w", err)
	}

	tmp, err := os.CreateTemp(filepath.Dir(s.path), filepath.Base(s.path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("creating temporary file: %w", err)
	}
	defer func() {
		if err != nil {
			// Best effort: the write already failed, and that is the
			// error the caller needs.
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()

	if _, err = tmp.Write(data); err != nil {
		return fmt.Errorf("writing temporary file: %w", err)
	}
	if err = tmp.Sync(); err != nil {
		return fmt.Errorf("flushing temporary file: %w", err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("closing temporary file: %w", err)
	}
	if err = os.Rename(tmp.Name(), s.path); err != nil {
		return fmt.Errorf("replacing data file: %w", err)
	}
	return nil
}

// Skill IDs used by the demo users. A test checks them against the skill
// graph built into the binary.
const (
	skillPHP        = 1
	skillLaravel    = 4
	skillMySQL      = 5
	skillJavaScript = 7
	skillReact      = 9
	skillDocker     = 13
	skillHTML       = 21
	skillCSS        = 22
	skillTypeScript = 26
	skillGit        = 233
)

// demoUsers returns the users a new data file starts with. All of it is
// invented for the demo.
func demoUsers() []User {
	return []User{
		{ID: "new-user", Label: "New user"},
		{
			ID:    "php-developer",
			Label: "PHP developer",
			Profile: profile.Profile{Held: []profile.Held{
				{Skill: skillPHP, Level: profile.Advanced, Years: 6},
				{Skill: skillLaravel, Level: profile.Advanced, Years: 5},
				{Skill: skillMySQL, Level: profile.Working, Years: 5},
				{Skill: skillGit, Level: profile.Working, Years: 6},
				{Skill: skillDocker, Level: profile.Basic, Years: 1},
			}},
		},
		{
			ID:    "junior-frontend-developer",
			Label: "Junior frontend developer",
			Profile: profile.Profile{Held: []profile.Held{
				{Skill: skillHTML, Level: profile.Working, Years: 2},
				{Skill: skillCSS, Level: profile.Working, Years: 2},
				{Skill: skillJavaScript, Level: profile.Basic, Years: 1},
				{Skill: skillGit, Level: profile.Basic, Years: 1},
			}},
			// Part-way there: HTML and CSS are already at their targets.
			Goal: &plan.Goal{
				Kind:  plan.Role,
				Label: "Frontend developer (React)",
				Requirements: []plan.Requirement{
					{Skill: skillHTML, Target: profile.Working},
					{Skill: skillCSS, Target: profile.Working},
					{Skill: skillJavaScript, Target: profile.Working},
					{Skill: skillTypeScript, Target: profile.Basic},
					{Skill: skillReact, Target: profile.Working},
					{Skill: skillGit, Target: profile.Working},
				},
			},
		},
	}
}

// DemoUsers returns a copy of the users a new data file starts with, for
// checks against the skill graph.
func DemoUsers() []User {
	return demoUsers()
}
