package plan

import (
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/profile"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
)

// Dropped is a skill that the goal no longer requires.
type Dropped struct {
	Skill skill.ID
	// Learned is true when the skill is held at its former target or
	// above. It stays in the profile either way.
	Learned bool
}

// Change says what a change to a goal did to its path. Every skill of
// the old and the new goal is in exactly one group.
type Change struct {
	Added    []skill.ID // required now, not before
	Dropped  []Dropped  // required before, not now
	Reopened []skill.ID // was done; the raised target put it above the held level
	Kept     []skill.ID // required before and now, and not reopened
}

// Empty reports whether the change left the path as it was.
func (c Change) Empty() bool {
	return len(c.Added) == 0 && len(c.Dropped) == 0 && len(c.Reopened) == 0
}

// Diff compares a goal with what it was before, in the light of the
// profile. Added, Reopened and Kept follow the order of current; Dropped
// follows the order of previous.
func Diff(previous, current Goal, p profile.Profile) Change {
	var c Change
	for _, req := range current.Requirements {
		before, was := previous.Target(req.Skill)
		held := p.Level(req.Skill)
		switch {
		case !was:
			c.Added = append(c.Added, req.Skill)
		case held >= before && held < req.Target:
			c.Reopened = append(c.Reopened, req.Skill)
		default:
			c.Kept = append(c.Kept, req.Skill)
		}
	}
	for _, req := range previous.Requirements {
		if _, still := current.Target(req.Skill); !still {
			c.Dropped = append(c.Dropped, Dropped{Skill: req.Skill, Learned: p.Level(req.Skill) >= req.Target})
		}
	}
	return c
}
