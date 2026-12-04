package plan

import (
	"strings"
	"testing"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/profile"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
)

const (
	sql      skill.ID = 92
	postgres skill.ID = 14
	git      skill.ID = 233
	golang   skill.ID = 458
)

func testGraph(t *testing.T) *skill.Graph {
	t.Helper()
	g, err := skill.Parse(strings.NewReader(`[
		{"id": 92, "name": "SQL", "parent_id": null},
		{"id": 14, "name": "PostgreSQL", "parent_id": 92},
		{"id": 233, "name": "Git", "parent_id": null},
		{"id": 458, "name": "Golang", "parent_id": null}
	]`))
	if err != nil {
		t.Fatalf("skill.Parse() error = %v", err)
	}
	return g
}

func TestGoalValidate(t *testing.T) {
	g := testGraph(t)
	valid := Goal{Kind: Stack, Label: "Move to Go", Requirements: []Requirement{
		{Skill: golang, Target: profile.Working},
		{Skill: git, Target: profile.Basic},
	}}

	tests := []struct {
		name    string
		change  func(*Goal)
		wantErr string
	}{
		{name: "valid", change: func(*Goal) {}},
		{name: "unknown kind", change: func(g *Goal) { g.Kind = "hobby" }, wantErr: "kind"},
		{name: "empty label", change: func(g *Goal) { g.Label = "  " }, wantErr: "label"},
		{name: "label too long", change: func(g *Goal) { g.Label = strings.Repeat("x", MaxLabelLen+1) }, wantErr: "label"},
		{name: "no requirements", change: func(g *Goal) { g.Requirements = nil }, wantErr: "at least one"},
		{name: "unknown skill", change: func(g *Goal) { g.Requirements[0].Skill = 9999 }, wantErr: "skill 9999 is not in the skill graph"},
		{name: "target none", change: func(g *Goal) { g.Requirements[0].Target = profile.None }, wantErr: "target"},
		{name: "target out of range", change: func(g *Goal) { g.Requirements[0].Target = profile.Advanced + 1 }, wantErr: "target"},
		{name: "skill required twice", change: func(g *Goal) { g.Requirements[1].Skill = golang }, wantErr: "more than once"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			goal := valid
			goal.Requirements = append([]Requirement(nil), valid.Requirements...)
			tt.change(&goal)

			err := goal.Validate(g)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() error = %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Validate() error = %v, want one containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestEveryKindIsValid(t *testing.T) {
	for _, k := range Kinds() {
		if !k.Valid() {
			t.Errorf("Kinds() lists %q, which Valid() rejects", k)
		}
	}
	if Kind("").Valid() {
		t.Error("the empty kind is valid")
	}
}

func TestGap(t *testing.T) {
	goal := Goal{Kind: Role, Label: "Backend developer", Requirements: []Requirement{
		{Skill: golang, Target: profile.Advanced},
		{Skill: postgres, Target: profile.Working},
		{Skill: sql, Target: profile.Working},
		{Skill: git, Target: profile.Basic},
	}}
	held := profile.Profile{Held: []profile.Held{
		{Skill: postgres, Level: profile.Basic}, // below target
		{Skill: sql, Level: profile.Working},    // at target
		{Skill: git, Level: profile.Advanced},   // above target
		// golang is not held
	}}

	tests := []struct {
		skill    skill.ID
		wantHeld profile.Level
		wantMet  bool
	}{
		{skill: golang, wantHeld: profile.None, wantMet: false},
		{skill: postgres, wantHeld: profile.Basic, wantMet: false},
		{skill: sql, wantHeld: profile.Working, wantMet: true},
		{skill: git, wantHeld: profile.Advanced, wantMet: true},
	}

	items := Gap(held, goal)

	if len(items) != len(tests) {
		t.Fatalf("Gap() returned %d items, want one per requirement (%d)", len(items), len(tests))
	}
	for i, tt := range tests {
		got := items[i]
		if got.Skill != tt.skill || got.Held != tt.wantHeld || got.Met() != tt.wantMet {
			t.Errorf("item %d = %+v (met %t), want skill %d held %v met %t",
				i, got, got.Met(), tt.skill, tt.wantHeld, tt.wantMet)
		}
		if got.Target != goal.Requirements[i].Target {
			t.Errorf("item %d target = %v, want %v", i, got.Target, goal.Requirements[i].Target)
		}
	}
}

func TestGapOfEmptyProfileMissesEverything(t *testing.T) {
	goal := Goal{Requirements: []Requirement{{Skill: git, Target: profile.Basic}}}
	for _, item := range Gap(profile.Profile{}, goal) {
		if item.Met() {
			t.Errorf("skill %d is met by an empty profile", item.Skill)
		}
	}
}

func TestGoalSetAndRemove(t *testing.T) {
	goal := Goal{Kind: Stack, Label: "Move to Go", Requirements: []Requirement{
		{Skill: golang, Target: profile.Working},
	}}

	goal.Set(Requirement{Skill: git, Target: profile.Basic})
	if target, ok := goal.Target(git); !ok || target != profile.Basic || len(goal.Requirements) != 2 {
		t.Errorf("after adding Git: target %v, required %t, %d requirements", target, ok, len(goal.Requirements))
	}

	goal.Set(Requirement{Skill: git, Target: profile.Advanced})
	if target, _ := goal.Target(git); target != profile.Advanced || len(goal.Requirements) != 2 {
		t.Errorf("after re-levelling Git: target %v, %d requirements", target, len(goal.Requirements))
	}

	if !goal.Remove(git) || goal.Remove(git) {
		t.Error("Remove() did not report true once and then false")
	}
	if _, ok := goal.Target(git); ok {
		t.Error("Git is still required after removing it")
	}
}
