// Package skill provides the skill graph: the fixed set of skills that
// profiles, goals and learning paths refer to.
package skill

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

// ID identifies a skill in the graph.
type ID int

// Skill is one entry of the skill graph.
type Skill struct {
	ID   ID     `json:"id"`
	Name string `json:"name"`
	// ParentID is nil for a root skill.
	ParentID *ID `json:"parent_id"`
}

// Graph is a validated set of skills. The zero value is an empty graph;
// use Parse to build one from data.
type Graph struct {
	byID   map[ID]Skill
	byName map[string]ID // keys are normalised with nameKey
	sorted []Skill       // by name, for listing
}

// Parse reads a JSON list of skills and validates it: IDs are unique, names
// are not empty, every parent exists and no parent chain loops back on itself.
func Parse(r io.Reader) (*Graph, error) {
	var skills []Skill
	if err := json.NewDecoder(r).Decode(&skills); err != nil {
		return nil, fmt.Errorf("decoding skills: %w", err)
	}
	if len(skills) == 0 {
		return nil, errors.New("no skills in the graph")
	}

	byID := make(map[ID]Skill, len(skills))
	byName := make(map[string]ID, len(skills))
	for _, s := range skills {
		key := nameKey(s.Name)
		if key == "" {
			return nil, fmt.Errorf("skill %d: empty name", s.ID)
		}
		if _, ok := byID[s.ID]; ok {
			return nil, fmt.Errorf("skill %d %q: duplicate ID", s.ID, s.Name)
		}
		if _, ok := byName[key]; ok {
			return nil, fmt.Errorf("skill %d %q: duplicate name", s.ID, s.Name)
		}
		byID[s.ID] = s
		byName[key] = s.ID
	}

	// Parents are checked in a second pass because a child may be listed
	// before its parent.
	for _, s := range skills {
		if err := checkParents(byID, s); err != nil {
			return nil, fmt.Errorf("skill %d %q: %w", s.ID, s.Name, err)
		}
	}

	slices.SortFunc(skills, func(a, b Skill) int {
		return cmp.Compare(nameKey(a.Name), nameKey(b.Name))
	})
	return &Graph{byID: byID, byName: byName, sorted: skills}, nil
}

// nameKey is the form in which names are compared: case and surrounding
// space do not matter.
func nameKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// checkParents walks from s to its root. A chain longer than the graph can
// only mean a cycle.
func checkParents(byID map[ID]Skill, s Skill) error {
	for steps := 0; s.ParentID != nil; steps++ {
		if steps >= len(byID) {
			return errors.New("parent chain forms a cycle")
		}
		parent, ok := byID[*s.ParentID]
		if !ok {
			return fmt.Errorf("parent %d not found", *s.ParentID)
		}
		s = parent
	}
	return nil
}

// Len reports the number of skills in the graph.
func (g *Graph) Len() int {
	return len(g.byID)
}

// Lookup returns the skill with the given ID.
func (g *Graph) Lookup(id ID) (Skill, bool) {
	s, ok := g.byID[id]
	return s, ok
}

// ByName returns the skill with the given name. Case and surrounding
// space are ignored.
func (g *Graph) ByName(name string) (Skill, bool) {
	id, ok := g.byName[nameKey(name)]
	if !ok {
		return Skill{}, false
	}
	return g.byID[id], true
}

// All returns every skill, sorted by name.
func (g *Graph) All() []Skill {
	return slices.Clone(g.sorted)
}

// Parent returns the parent of the skill, if it has one.
func (g *Graph) Parent(id ID) (Skill, bool) {
	s, ok := g.byID[id]
	if !ok || s.ParentID == nil {
		return Skill{}, false
	}
	parent, ok := g.byID[*s.ParentID]
	return parent, ok
}

// Depth returns the number of ancestors of the skill: 0 for a root.
func (g *Graph) Depth(id ID) int {
	depth := 0
	for parent, ok := g.Parent(id); ok; parent, ok = g.Parent(parent.ID) {
		depth++
	}
	return depth
}
