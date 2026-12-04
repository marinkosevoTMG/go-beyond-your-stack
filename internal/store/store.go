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
)

// formatVersion is written to the data file, so that a later format can
// tell which one it is reading.
const formatVersion = 1

// User is one demo user. Users are labelled by what they are and carry
// no personal details.
type User struct {
	ID    string `json:"id"`
	Label string `json:"label"`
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
	return slices.Clone(s.doc.Users), nil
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

// demoUsers returns the users a new data file starts with.
func demoUsers() []User {
	return []User{
		{ID: "new-user", Label: "New user"},
		{ID: "php-developer", Label: "PHP developer"},
		{ID: "junior-frontend-developer", Label: "Junior frontend developer"},
	}
}
