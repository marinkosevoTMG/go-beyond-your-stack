// Package plan provides goals and what follows from them: the gap between
// a goal and a profile, and the learning path that closes it. It does no I/O.
package plan

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/profile"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
)

// Kind says what a goal is: a role, a project or a new stack.
type Kind string

// The three kinds of goal.
const (
	Role    Kind = "role"
	Project Kind = "project"
	Stack   Kind = "stack"
)

// Kinds returns every kind, in the order they are shown.
func Kinds() []Kind {
	return []Kind{Role, Project, Stack}
}

// Valid reports whether k is one of the three kinds.
func (k Kind) Valid() bool {
	return slices.Contains(Kinds(), k)
}

// Requirement is a skill and the level a goal needs it at.
type Requirement struct {
	Skill  skill.ID      `json:"skill"`
	Target profile.Level `json:"target"`
}

// MaxLabelLen is the longest label a goal can have, in bytes.
const MaxLabelLen = 80

// Goal is what a user is working towards. Every goal has the same shape,
// wherever its requirements came from.
type Goal struct {
	Kind         Kind          `json:"kind"`
	Label        string        `json:"label"`
	Requirements []Requirement `json:"requirements"`
}

// Validate checks the goal against the skill graph. Its errors are
// written for users.
func (g Goal) Validate(graph *skill.Graph) error {
	if !g.Kind.Valid() {
		return fmt.Errorf("goal kind must be role, project or stack, got %q", g.Kind)
	}
	if label := strings.TrimSpace(g.Label); label == "" || len(g.Label) > MaxLabelLen {
		return fmt.Errorf("goal label must have between 1 and %d characters", MaxLabelLen)
	}
	if len(g.Requirements) == 0 {
		return errors.New("a goal needs at least one skill")
	}
	seen := make(map[skill.ID]bool, len(g.Requirements))
	for _, r := range g.Requirements {
		sk, ok := graph.Lookup(r.Skill)
		if !ok {
			return fmt.Errorf("skill %d is not in the skill graph", r.Skill)
		}
		if r.Target < profile.Basic || r.Target > profile.Advanced {
			return fmt.Errorf("target level of %s must be basic, working or advanced", sk.Name)
		}
		if seen[r.Skill] {
			return fmt.Errorf("%s is required more than once", sk.Name)
		}
		seen[r.Skill] = true
	}
	return nil
}

// GapItem compares one requirement of a goal with a profile.
type GapItem struct {
	Skill  skill.ID
	Held   profile.Level
	Target profile.Level
}

// Met reports whether the skill is held at the target level or above.
func (i GapItem) Met() bool {
	return i.Held >= i.Target
}

// Gap compares every requirement of the goal with the profile, in the
// goal's order. The items that are not met are the gap.
func Gap(p profile.Profile, g Goal) []GapItem {
	items := make([]GapItem, 0, len(g.Requirements))
	for _, r := range g.Requirements {
		items = append(items, GapItem{Skill: r.Skill, Held: p.Level(r.Skill), Target: r.Target})
	}
	return items
}

// Target returns the level the goal needs the skill at, and whether the
// skill is required at all.
func (g Goal) Target(id skill.ID) (profile.Level, bool) {
	for _, r := range g.Requirements {
		if r.Skill == id {
			return r.Target, true
		}
	}
	return profile.None, false
}

// Set adds the requirement, or changes the target of a skill that is
// already required. Use Validate afterwards.
func (g *Goal) Set(req Requirement) {
	for i := range g.Requirements {
		if g.Requirements[i].Skill == req.Skill {
			g.Requirements[i] = req
			return
		}
	}
	g.Requirements = append(g.Requirements, req)
}

// Remove drops the skill from the goal and reports whether it was required.
func (g *Goal) Remove(id skill.ID) bool {
	before := len(g.Requirements)
	g.Requirements = slices.DeleteFunc(g.Requirements, func(r Requirement) bool { return r.Skill == id })
	return len(g.Requirements) < before
}
