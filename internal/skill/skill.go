// Package skill provides the skill graph: the fixed set of skills that
// profiles, goals and learning paths refer to.
package skill

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	byID map[ID]Skill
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
	for _, s := range skills {
		if strings.TrimSpace(s.Name) == "" {
			return nil, fmt.Errorf("skill %d: empty name", s.ID)
		}
		if _, ok := byID[s.ID]; ok {
			return nil, fmt.Errorf("skill %d %q: duplicate ID", s.ID, s.Name)
		}
		byID[s.ID] = s
	}

	// Parents are checked in a second pass because a child may be listed
	// before its parent.
	for _, s := range skills {
		if err := checkParents(byID, s); err != nil {
			return nil, fmt.Errorf("skill %d %q: %w", s.ID, s.Name, err)
		}
	}
	return &Graph{byID: byID}, nil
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
