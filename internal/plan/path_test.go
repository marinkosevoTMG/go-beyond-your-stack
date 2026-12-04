package plan

import (
	"strings"
	"testing"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/profile"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
)

// Skills of pathGraph. Depths: JavaScript 0, TypeScript 1, Angular 2,
// Node.js 1, Git 0, CSS 0.
const (
	javascript skill.ID = 7
	typescript skill.ID = 26
	angular    skill.ID = 181
	nodejs     skill.ID = 33
	css        skill.ID = 22
)

func pathGraph(t *testing.T) *skill.Graph {
	t.Helper()
	g, err := skill.Parse(strings.NewReader(`[
		{"id": 181, "name": "Angular", "parent_id": 26},
		{"id": 26, "name": "TypeScript", "parent_id": 7},
		{"id": 33, "name": "Node.js", "parent_id": 7},
		{"id": 7, "name": "JavaScript", "parent_id": null},
		{"id": 233, "name": "Git", "parent_id": null},
		{"id": 22, "name": "CSS", "parent_id": null}
	]`))
	if err != nil {
		t.Fatalf("skill.Parse() error = %v", err)
	}
	return g
}

func goalOf(reqs ...Requirement) Goal {
	return Goal{Kind: Role, Label: "Test goal", Requirements: reqs}
}

func stepSkills(steps []Step) []skill.ID {
	ids := make([]skill.ID, 0, len(steps))
	for _, s := range steps {
		ids = append(ids, s.Skill)
	}
	return ids
}

func TestPathOrder(t *testing.T) {
	g := pathGraph(t)
	tests := []struct {
		name string
		goal Goal
		want []skill.ID
	}{
		{
			name: "shallowest first, so a parent comes before its child",
			goal: goalOf(
				Requirement{Skill: angular, Target: profile.Basic},
				Requirement{Skill: typescript, Target: profile.Basic},
				Requirement{Skill: javascript, Target: profile.Basic},
			),
			want: []skill.ID{javascript, typescript, angular},
		},
		{
			name: "same depth is ordered by name, whatever the case",
			goal: goalOf(
				Requirement{Skill: javascript, Target: profile.Basic},
				Requirement{Skill: git, Target: profile.Basic},
				Requirement{Skill: css, Target: profile.Basic},
			),
			want: []skill.ID{css, git, javascript},
		},
		{
			name: "depth wins over name",
			goal: goalOf(
				Requirement{Skill: angular, Target: profile.Basic},
				Requirement{Skill: nodejs, Target: profile.Basic},
				Requirement{Skill: git, Target: profile.Basic},
			),
			want: []skill.ID{git, nodejs, angular},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stepSkills(Path(g, profile.Profile{}, tt.goal))
			if len(got) != len(tt.want) {
				t.Fatalf("Path() has %d steps, want %d", len(got), len(tt.want))
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("Path() order = %v, want %v", got, tt.want)
				}
			}
			// The goal's own order must not matter.
			reversed := tt.goal
			reversed.Requirements = append([]Requirement(nil), tt.goal.Requirements...)
			for i, j := 0, len(reversed.Requirements)-1; i < j; i, j = i+1, j-1 {
				reversed.Requirements[i], reversed.Requirements[j] = reversed.Requirements[j], reversed.Requirements[i]
			}
			again := stepSkills(Path(g, profile.Profile{}, reversed))
			for i := range again {
				if again[i] != tt.want[i] {
					t.Fatalf("Path() order depends on the goal's order: %v, want %v", again, tt.want)
				}
			}
		})
	}
}

func TestPathStatus(t *testing.T) {
	g := pathGraph(t)
	goal := goalOf(
		Requirement{Skill: css, Target: profile.Working},
		Requirement{Skill: git, Target: profile.Working},
		Requirement{Skill: javascript, Target: profile.Working},
		Requirement{Skill: typescript, Target: profile.Basic},
	)
	tests := []struct {
		name     string
		held     []profile.Held
		want     []Status // for CSS, Git, JavaScript, TypeScript
		wantDone int
		wantAll  bool
	}{
		{
			name: "nothing held: the first step is next",
			want: []Status{Next, Later, Later, Later},
		},
		{
			name: "the first step done: the second is next",
			held: []profile.Held{{Skill: css, Level: profile.Working}},
			want: []Status{Done, Next, Later, Later}, wantDone: 1,
		},
		{
			name: "held below the target is not done",
			held: []profile.Held{{Skill: css, Level: profile.Basic}},
			want: []Status{Next, Later, Later, Later},
		},
		{
			name: "held above the target is done",
			held: []profile.Held{{Skill: css, Level: profile.Advanced}},
			want: []Status{Done, Next, Later, Later}, wantDone: 1,
		},
		{
			name: "a later step done out of order: next is still the first open one",
			held: []profile.Held{{Skill: javascript, Level: profile.Working}},
			want: []Status{Next, Later, Done, Later}, wantDone: 1,
		},
		{
			name: "everything done: no step is next",
			held: []profile.Held{
				{Skill: css, Level: profile.Working}, {Skill: git, Level: profile.Working},
				{Skill: javascript, Level: profile.Working}, {Skill: typescript, Level: profile.Basic},
			},
			want: []Status{Done, Done, Done, Done}, wantDone: 4, wantAll: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			steps := Path(g, profile.Profile{Held: tt.held}, goal)
			if len(steps) != len(tt.want) {
				t.Fatalf("Path() has %d steps, want %d", len(steps), len(tt.want))
			}
			for i, s := range steps {
				if s.Status != tt.want[i] {
					t.Errorf("step %d (skill %d) is %v, want %v", i, s.Skill, s.Status, tt.want[i])
				}
			}
			done, total := Progress(steps)
			if done != tt.wantDone || total != len(tt.want) {
				t.Errorf("Progress() = %d of %d, want %d of %d", done, total, tt.wantDone, len(tt.want))
			}
			if got := done == total; got != tt.wantAll {
				t.Errorf("all done = %t, want %t", got, tt.wantAll)
			}
		})
	}
}

func TestPathBuildsOn(t *testing.T) {
	g := pathGraph(t)
	tests := []struct {
		name string
		held []profile.Held
		goal Goal
		want map[skill.ID]skill.ID // step skill -> the parent it builds on
	}{
		{
			name: "parent is also in the path",
			goal: goalOf(
				Requirement{Skill: javascript, Target: profile.Basic},
				Requirement{Skill: typescript, Target: profile.Basic},
			),
			want: map[skill.ID]skill.ID{typescript: javascript},
		},
		{
			name: "parent is held but not required",
			held: []profile.Held{{Skill: javascript, Level: profile.Basic}},
			goal: goalOf(Requirement{Skill: typescript, Target: profile.Basic}),
			want: map[skill.ID]skill.ID{typescript: javascript},
		},
		{
			name: "parent is neither held nor required: no claim is made",
			goal: goalOf(Requirement{Skill: typescript, Target: profile.Basic}),
			want: map[skill.ID]skill.ID{},
		},
		{
			name: "a root skill builds on nothing",
			goal: goalOf(Requirement{Skill: git, Target: profile.Basic}),
			want: map[skill.ID]skill.ID{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, s := range Path(g, profile.Profile{Held: tt.held}, tt.goal) {
				want, wantOK := tt.want[s.Skill]
				if s.HasBuildsOn != wantOK || (wantOK && s.BuildsOn != want) {
					t.Errorf("step %d builds on %d (%t), want %d (%t)", s.Skill, s.BuildsOn, s.HasBuildsOn, want, wantOK)
				}
			}
		})
	}
}

func TestStepCarriesHeldAndTargetLevels(t *testing.T) {
	steps := Path(pathGraph(t),
		profile.Profile{Held: []profile.Held{{Skill: git, Level: profile.Basic}}},
		goalOf(Requirement{Skill: git, Target: profile.Advanced}))
	if len(steps) != 1 || steps[0].Held != profile.Basic || steps[0].Target != profile.Advanced {
		t.Errorf("steps = %+v, want Git from basic to advanced", steps)
	}
}

func TestEveryStatusHasAName(t *testing.T) {
	// If a status is added after Later without a name, this fails.
	if got, want := len(statusNames), int(Later)+1; got != want {
		t.Fatalf("statusNames has %d entries, want %d: a status was added without a name", got, want)
	}
	for s := Done; s <= Later; s++ {
		if name := s.String(); name == "" || strings.HasPrefix(name, "Status(") {
			t.Errorf("status %d has no name", int(s))
		}
	}
}

func TestSuggestParents(t *testing.T) {
	g := pathGraph(t)
	req := func(ids ...skill.ID) []Requirement {
		var reqs []Requirement
		for _, id := range ids {
			reqs = append(reqs, Requirement{Skill: id, Target: profile.Working})
		}
		return reqs
	}
	tests := []struct {
		name string
		held []profile.Held
		reqs []Requirement
		want []Suggestion
	}{
		{
			name: "a parent that is neither held nor proposed is suggested",
			reqs: req(typescript),
			want: []Suggestion{{Parent: javascript, For: typescript}},
		},
		{
			name: "a held parent is not suggested",
			held: []profile.Held{{Skill: javascript, Level: profile.Basic}},
			reqs: req(typescript),
		},
		{
			name: "a proposed parent is not suggested",
			reqs: req(typescript, javascript),
		},
		{
			name: "a parent shared by two skills is suggested once, for the first",
			reqs: req(typescript, nodejs),
			want: []Suggestion{{Parent: javascript, For: typescript}},
		},
		{
			name: "only the direct parent is suggested",
			reqs: req(angular),
			want: []Suggestion{{Parent: typescript, For: angular}},
		},
		{
			name: "a root skill has no parent to suggest",
			reqs: req(git),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SuggestParents(g, profile.Profile{Held: tt.held}, tt.reqs)
			if len(got) != len(tt.want) {
				t.Fatalf("SuggestParents() = %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("suggestion %d = %+v, want %+v", i, got[i], tt.want[i])
				}
			}
		})
	}
}
