// Package catalogue provides the hand-written goals a user can pick
// instead of describing one. All of them are invented for the demo.
package catalogue

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/plan"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/profile"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
)

//go:embed catalogue.json
var builtIn []byte

// Entry is one goal of the catalogue.
type Entry struct {
	ID   string
	Goal plan.Goal
}

// Catalogue is a validated list of goals.
type Catalogue struct {
	entries []Entry
}

// fileEntry is the layout of one goal in the catalogue file. Skills are
// written by name there, so that the file can be read and reviewed.
type fileEntry struct {
	ID           string    `json:"id"`
	Kind         plan.Kind `json:"kind"`
	Label        string    `json:"label"`
	Requirements []struct {
		Skill string        `json:"skill"`
		Level profile.Level `json:"level"`
	} `json:"requirements"`
}

// Load returns the catalogue built into the binary, checked against graph.
func Load(graph *skill.Graph) (*Catalogue, error) {
	return Parse(bytes.NewReader(builtIn), graph)
}

// Parse reads a catalogue and checks every goal against graph.
func Parse(r io.Reader, graph *skill.Graph) (*Catalogue, error) {
	var file []fileEntry
	if err := json.NewDecoder(r).Decode(&file); err != nil {
		return nil, fmt.Errorf("decoding catalogue: %w", err)
	}
	if len(file) == 0 {
		return nil, errors.New("no goals in the catalogue")
	}

	entries := make([]Entry, 0, len(file))
	seen := make(map[string]bool, len(file))
	for i, fe := range file {
		if fe.ID == "" {
			return nil, fmt.Errorf("goal %d: empty ID", i+1)
		}
		if seen[fe.ID] {
			return nil, fmt.Errorf("goal %q: duplicate ID", fe.ID)
		}
		seen[fe.ID] = true

		goal := plan.Goal{Kind: fe.Kind, Label: fe.Label}
		for _, fr := range fe.Requirements {
			sk, ok := graph.ByName(fr.Skill)
			if !ok {
				return nil, fmt.Errorf("goal %q: skill %q is not in the skill graph", fe.ID, fr.Skill)
			}
			goal.Requirements = append(goal.Requirements, plan.Requirement{Skill: sk.ID, Target: fr.Level})
		}
		if err := goal.Validate(graph); err != nil {
			return nil, fmt.Errorf("goal %q: %w", fe.ID, err)
		}
		entries = append(entries, Entry{ID: fe.ID, Goal: goal})
	}
	return &Catalogue{entries: entries}, nil
}

// Entries returns every goal in the order of the file.
func (c *Catalogue) Entries() []Entry {
	return slices.Clone(c.entries)
}

// Lookup returns the goal with the given ID.
func (c *Catalogue) Lookup(id string) (Entry, bool) {
	i := slices.IndexFunc(c.entries, func(e Entry) bool { return e.ID == id })
	if i < 0 {
		return Entry{}, false
	}
	return c.entries[i], true
}
