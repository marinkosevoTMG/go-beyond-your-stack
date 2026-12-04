package plan

import (
	"slices"
	"testing"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/profile"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
)

func TestDiff(t *testing.T) {
	// The profile: CSS and Git at working, JavaScript at basic.
	held := profile.Profile{Held: []profile.Held{
		{Skill: css, Level: profile.Working},
		{Skill: git, Level: profile.Working},
		{Skill: javascript, Level: profile.Basic},
	}}
	req := func(id skill.ID, target profile.Level) Requirement {
		return Requirement{Skill: id, Target: target}
	}

	tests := []struct {
		name     string
		previous []Requirement
		current  []Requirement
		want     Change
	}{
		{
			name:     "nothing changed: everything is kept",
			previous: []Requirement{req(css, profile.Working), req(typescript, profile.Basic)},
			current:  []Requirement{req(css, profile.Working), req(typescript, profile.Basic)},
			want:     Change{Kept: []skill.ID{css, typescript}},
		},
		{
			name:     "a skill only in the new goal is added",
			previous: []Requirement{req(css, profile.Working)},
			current:  []Requirement{req(css, profile.Working), req(nodejs, profile.Basic)},
			want:     Change{Added: []skill.ID{nodejs}, Kept: []skill.ID{css}},
		},
		{
			name:     "a skill only in the old goal is dropped",
			previous: []Requirement{req(css, profile.Working), req(typescript, profile.Basic)},
			current:  []Requirement{req(css, profile.Working)},
			want:     Change{Dropped: []Dropped{{Skill: typescript}}, Kept: []skill.ID{css}},
		},
		{
			name:     "a dropped skill that was learned is marked so",
			previous: []Requirement{req(git, profile.Working), req(css, profile.Working)},
			current:  []Requirement{req(css, profile.Working)},
			want:     Change{Dropped: []Dropped{{Skill: git, Learned: true}}, Kept: []skill.ID{css}},
		},
		{
			name:     "a dropped skill held below its former target was not learned",
			previous: []Requirement{req(javascript, profile.Working), req(css, profile.Working)},
			current:  []Requirement{req(css, profile.Working)},
			want:     Change{Dropped: []Dropped{{Skill: javascript}}, Kept: []skill.ID{css}},
		},
		{
			name:     "a finished step whose target rises above the held level is reopened",
			previous: []Requirement{req(css, profile.Working)},
			current:  []Requirement{req(css, profile.Advanced)},
			want:     Change{Reopened: []skill.ID{css}},
		},
		{
			name:     "an open step whose target rises is kept, not reopened",
			previous: []Requirement{req(javascript, profile.Working)},
			current:  []Requirement{req(javascript, profile.Advanced)},
			want:     Change{Kept: []skill.ID{javascript}},
		},
		{
			name:     "a finished step whose target rises but stays met is kept",
			previous: []Requirement{req(css, profile.Basic)},
			current:  []Requirement{req(css, profile.Working)},
			want:     Change{Kept: []skill.ID{css}},
		},
		{
			name:     "a lowered target is kept",
			previous: []Requirement{req(css, profile.Advanced)},
			current:  []Requirement{req(css, profile.Working)},
			want:     Change{Kept: []skill.ID{css}},
		},
		{
			name:     "a whole new goal: old skills dropped, new ones added, shared ones kept",
			previous: []Requirement{req(css, profile.Working), req(javascript, profile.Working)},
			current:  []Requirement{req(javascript, profile.Working), req(nodejs, profile.Basic)},
			want:     Change{Added: []skill.ID{nodejs}, Dropped: []Dropped{{Skill: css, Learned: true}}, Kept: []skill.ID{javascript}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Diff(Goal{Requirements: tt.previous}, Goal{Requirements: tt.current}, held)
			if !slices.Equal(got.Added, tt.want.Added) {
				t.Errorf("Added = %v, want %v", got.Added, tt.want.Added)
			}
			if !slices.Equal(got.Dropped, tt.want.Dropped) {
				t.Errorf("Dropped = %v, want %v", got.Dropped, tt.want.Dropped)
			}
			if !slices.Equal(got.Reopened, tt.want.Reopened) {
				t.Errorf("Reopened = %v, want %v", got.Reopened, tt.want.Reopened)
			}
			if !slices.Equal(got.Kept, tt.want.Kept) {
				t.Errorf("Kept = %v, want %v", got.Kept, tt.want.Kept)
			}
		})
	}
}

func TestChangeEmpty(t *testing.T) {
	if !(Change{Kept: []skill.ID{css}}).Empty() {
		t.Error("a change that only keeps skills should be empty")
	}
	if (Change{Added: []skill.ID{css}}).Empty() {
		t.Error("a change that adds a skill should not be empty")
	}
}
