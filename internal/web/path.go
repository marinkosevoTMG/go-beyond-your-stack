package web

import (
	"fmt"
	"net/http"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/plan"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/profile"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/store"
)

// stepRow is one step as the Path page shows it.
type stepRow struct {
	Skill    skill.Skill
	Held     profile.Level
	Target   profile.Level
	Status   plan.Status
	BuildsOn string // name of the parent skill, or empty
}

// Open reports whether the step can still be marked done.
func (r stepRow) Open() bool {
	return r.Status != plan.Done
}

// pathPage is the data of the Path page.
type pathPage struct {
	Title string
	User  store.User
	Steps []stepRow
	Done  int
	Total int
}

// AllDone reports whether every step of the path is done.
func (p pathPage) AllDone() bool {
	return p.Total > 0 && p.Done == p.Total
}

func (s *Server) handlePath(w http.ResponseWriter, r *http.Request) {
	u, ok := s.userFromPath(w, r)
	if !ok {
		return
	}
	page := pathPage{Title: "Path", User: u}
	if u.Goal != nil {
		steps := plan.Path(s.graph, u.Profile, *u.Goal)
		page.Done, page.Total = plan.Progress(steps)
		for _, step := range steps {
			// The goal was checked against the graph when it was saved.
			sk, _ := s.graph.Lookup(step.Skill)
			row := stepRow{Skill: sk, Held: step.Held, Target: step.Target, Status: step.Status}
			if step.HasBuildsOn {
				parent, _ := s.graph.Lookup(step.BuildsOn)
				row.BuildsOn = parent.Name
			}
			page.Steps = append(page.Steps, row)
		}
	}
	s.render(w, r, http.StatusOK, "path", page)
}

// handleStepDone records that a step is done by raising the skill in the
// profile to the step's target. No done flag is stored: a step is done
// whenever the profile says so.
func (s *Server) handleStepDone(w http.ResponseWriter, r *http.Request) {
	u, ok := s.userWithGoal(w, r)
	if !ok {
		return
	}
	sk, ok := s.requiredSkillFromPath(w, r, u)
	if !ok {
		return
	}

	err := s.store.UpdateUser(r.Context(), u.ID, func(u *store.User) error {
		if u.Goal == nil {
			return nil // the goal went away meanwhile; nothing to do
		}
		target, required := u.Goal.Target(sk.ID)
		if !required || u.Profile.Level(sk.ID) >= target {
			return nil // already done, or no longer part of the goal
		}
		held := profile.Held{Skill: sk.ID, Level: target}
		for _, h := range u.Profile.Held {
			if h.Skill == sk.ID {
				held.Years = h.Years
			}
		}
		return u.Profile.Set(held)
	})
	if err != nil {
		s.serverError(w, r, fmt.Errorf("marking step done: %w", err))
		return
	}
	http.Redirect(w, r, "/users/"+u.ID+"/path", http.StatusSeeOther)
}
