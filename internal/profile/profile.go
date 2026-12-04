// Package profile provides what a user holds: skills, each with a level
// and years of experience.
package profile

import (
	"fmt"
	"slices"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
)

// Level says how well a skill is held. Levels are ordered, so they can be
// compared with < and >.
type Level int

// The four levels, lowest first. None means the skill is not held.
const (
	None Level = iota
	Basic
	Working
	Advanced
)

// levelNames gives each level the name used in forms and in stored data.
var levelNames = [...]string{
	None:     "none",
	Basic:    "basic",
	Working:  "working",
	Advanced: "advanced",
}

// String returns the level's name.
func (l Level) String() string {
	if l < 0 || int(l) >= len(levelNames) {
		return fmt.Sprintf("Level(%d)", int(l))
	}
	return levelNames[l]
}

// ParseLevel returns the level with the given name.
func ParseLevel(name string) (Level, error) {
	i := slices.Index(levelNames[:], name)
	if i < 0 {
		return None, fmt.Errorf("unknown level %q", name)
	}
	return Level(i), nil
}

// MarshalText stores a level by its name, so that the data file stays
// readable and survives a reordering of the constants.
func (l Level) MarshalText() ([]byte, error) {
	if l < 0 || int(l) >= len(levelNames) {
		return nil, fmt.Errorf("level %d has no name", int(l))
	}
	return []byte(levelNames[l]), nil
}

// UnmarshalText reads a level stored by MarshalText.
func (l *Level) UnmarshalText(text []byte) error {
	parsed, err := ParseLevel(string(text))
	if err != nil {
		return err
	}
	*l = parsed
	return nil
}

// HeldLevels returns the levels a held skill can have, lowest first.
func HeldLevels() []Level {
	return []Level{Basic, Working, Advanced}
}

// MaxYears is the most years of experience a held skill can carry.
const MaxYears = 60

// Held is one skill of a profile. Years never affect the gap; they are
// kept apart from the level on purpose.
type Held struct {
	Skill skill.ID `json:"skill"`
	Level Level    `json:"level"`
	Years int      `json:"years"`
}

// Profile is the set of skills a user holds. The zero value is an empty
// profile.
type Profile struct {
	Held []Held `json:"held"`
}

// Level returns the level at which the skill is held, or None.
func (p Profile) Level(id skill.ID) Level {
	for _, h := range p.Held {
		if h.Skill == id {
			return h.Level
		}
	}
	return None
}

// Set adds h to the profile, or replaces the entry for the same skill.
func (p *Profile) Set(h Held) error {
	if h.Level < Basic || h.Level > Advanced {
		return fmt.Errorf("level must be basic, working or advanced, got %v", h.Level)
	}
	if h.Years < 0 || h.Years > MaxYears {
		return fmt.Errorf("years must be between 0 and %d, got %d", MaxYears, h.Years)
	}
	for i := range p.Held {
		if p.Held[i].Skill == h.Skill {
			p.Held[i] = h
			return nil
		}
	}
	p.Held = append(p.Held, h)
	return nil
}

// Remove takes the skill out of the profile and reports whether it was held.
func (p *Profile) Remove(id skill.ID) bool {
	before := len(p.Held)
	p.Held = slices.DeleteFunc(p.Held, func(h Held) bool { return h.Skill == id })
	return len(p.Held) < before
}
