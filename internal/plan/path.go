package plan

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/profile"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
)

// Status says where a step stands. It is always worked out from the
// profile and never stored.
type Status int

// The three statuses of a step.
const (
	Done  Status = iota // the skill is held at the target level or above
	Next                // the first step in order that is not done
	Later               // every other step that is not done
)

var statusNames = [...]string{
	Done:  "done",
	Next:  "next",
	Later: "later",
}

// String returns the status's name.
func (s Status) String() string {
	if s < 0 || int(s) >= len(statusNames) {
		return fmt.Sprintf("Status(%d)", int(s))
	}
	return statusNames[s]
}

// Step is one requirement of a goal as part of a learning path.
type Step struct {
	Skill  skill.ID
	Held   profile.Level
	Target profile.Level
	Status Status
	// BuildsOn is the skill's parent, set only when HasBuildsOn is true:
	// when the parent is held or is itself a step of the path. The skill
	// graph groups skills; it does not prove that a parent is required.
	BuildsOn    skill.ID
	HasBuildsOn bool
}

// Path turns a goal into ordered steps, one per requirement. Requirements
// that are already met are included as done steps, so that finished work
// stays visible when the goal changes.
//
// The order is fixed: shallowest skills of the graph first, which puts a
// parent before its child, then by name.
func Path(graph *skill.Graph, p profile.Profile, g Goal) []Step {
	steps := make([]Step, 0, len(g.Requirements))
	for _, item := range Gap(p, g) {
		step := Step{Skill: item.Skill, Held: item.Held, Target: item.Target, Status: Later}
		if item.Met() {
			step.Status = Done
		}
		if parent, ok := graph.Parent(item.Skill); ok {
			_, required := g.Target(parent.ID)
			if required || p.Level(parent.ID) > profile.None {
				step.BuildsOn, step.HasBuildsOn = parent.ID, true
			}
		}
		steps = append(steps, step)
	}

	name := func(id skill.ID) string {
		s, _ := graph.Lookup(id)
		return strings.ToLower(s.Name)
	}
	slices.SortFunc(steps, func(a, b Step) int {
		return cmp.Or(
			cmp.Compare(graph.Depth(a.Skill), graph.Depth(b.Skill)),
			cmp.Compare(name(a.Skill), name(b.Skill)),
			cmp.Compare(a.Skill, b.Skill),
		)
	})

	for i := range steps {
		if steps[i].Status != Done {
			steps[i].Status = Next
			break
		}
	}
	return steps
}

// Progress counts the done steps and all steps of a path.
func Progress(steps []Step) (done, total int) {
	for _, s := range steps {
		if s.Status == Done {
			done++
		}
	}
	return done, len(steps)
}

// Suggestion is a parent skill offered for a goal because a proposed
// skill builds on it.
type Suggestion struct {
	Parent skill.ID
	For    skill.ID // the proposed skill that builds on Parent
}

// SuggestParents returns the direct parents of the proposed skills that
// are neither held nor proposed themselves. They are offered, never added:
// the skill graph groups skills and does not prove a prerequisite.
func SuggestParents(graph *skill.Graph, p profile.Profile, proposed []Requirement) []Suggestion {
	taken := make(map[skill.ID]bool, len(proposed))
	for _, req := range proposed {
		taken[req.Skill] = true
	}
	var suggestions []Suggestion
	for _, req := range proposed {
		parent, ok := graph.Parent(req.Skill)
		if !ok || taken[parent.ID] || p.Level(parent.ID) > profile.None {
			continue
		}
		taken[parent.ID] = true
		suggestions = append(suggestions, Suggestion{Parent: parent.ID, For: req.Skill})
	}
	return suggestions
}
