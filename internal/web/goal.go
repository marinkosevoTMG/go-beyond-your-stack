package web

import (
	"cmp"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/catalogue"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/plan"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/profile"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/store"
)

// sourceCatalogue names the catalogue as the origin of a proposal.
const sourceCatalogue = "catalogue"

// knownSource returns source if it names a real origin of proposals, so
// that text made up by a client is never shown as one.
func knownSource(source string) string {
	if source == sourceCatalogue {
		return source
	}
	return ""
}

// kindGroup is the catalogue goals of one kind.
type kindGroup struct {
	Kind    plan.Kind
	Entries []catalogue.Entry
}

// goalPage is the data of the Goal page.
type goalPage struct {
	Title  string
	User   store.User
	Groups []kindGroup
}

func (s *Server) handleGoal(w http.ResponseWriter, r *http.Request) {
	u, ok := s.userFromPath(w, r)
	if !ok {
		return
	}
	entries := s.catalogue.Entries()
	groups := make([]kindGroup, 0, len(plan.Kinds()))
	for _, k := range plan.Kinds() {
		group := kindGroup{Kind: k}
		for _, e := range entries {
			if e.Goal.Kind == k {
				group.Entries = append(group.Entries, e)
			}
		}
		groups = append(groups, group)
	}
	s.render(w, r, http.StatusOK, "goal", goalPage{Title: "Goal", User: u, Groups: groups})
}

// reviewRow is one proposed requirement on the Review page.
type reviewRow struct {
	Skill    skill.Skill
	Level    profile.Level
	Included bool
}

// reviewPage is the data of the Review page. A proposal lives only in
// this page's form until it is confirmed.
type reviewPage struct {
	Title  string
	User   store.User
	Kind   plan.Kind
	Label  string
	Source string
	Rows   []reviewRow
	Kinds  []plan.Kind
	Levels []profile.Level
	Error  string
}

func (s *Server) handleProposal(w http.ResponseWriter, r *http.Request) {
	u, ok := s.userFromPath(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	entry, ok := s.catalogue.Lookup(r.PostFormValue("catalogue"))
	if !ok {
		s.notFound(w, r, "There is no such goal in the catalogue.")
		return
	}

	rows := make([]reviewRow, 0, len(entry.Goal.Requirements))
	for _, req := range entry.Goal.Requirements {
		// The catalogue was checked against the graph at start.
		sk, _ := s.graph.Lookup(req.Skill)
		rows = append(rows, reviewRow{Skill: sk, Level: req.Target, Included: true})
	}
	s.renderReview(w, r, http.StatusOK, reviewPage{
		User:   u,
		Kind:   entry.Goal.Kind,
		Label:  entry.Goal.Label,
		Source: sourceCatalogue,
		Rows:   rows,
	})
}

func (s *Server) renderReview(w http.ResponseWriter, r *http.Request, status int, page reviewPage) {
	page.Title = "Review the goal"
	page.Kinds = plan.Kinds()
	page.Levels = profile.HeldLevels()
	s.render(w, r, status, "review", page)
}

// parseReview reads a posted Review form as untrusted input. It returns
// the goal made of the ticked rows, the rows for showing the form again,
// and a message that is empty when the form is valid.
func (s *Server) parseReview(r *http.Request) (goal plan.Goal, rows []reviewRow, message string) {
	goal = plan.Goal{
		Kind:  plan.Kind(r.PostFormValue("kind")),
		Label: strings.TrimSpace(r.PostFormValue("label")),
	}

	seen := make(map[skill.ID]bool)
	for _, field := range r.PostForm["skill"] {
		n, err := strconv.Atoi(field)
		sk, ok := s.graph.Lookup(skill.ID(n))
		if err != nil || !ok {
			message = "The form names a skill that is not in the skill graph."
			continue
		}
		if seen[sk.ID] {
			message = fmt.Sprintf("%s is listed more than once.", sk.Name)
			continue
		}
		seen[sk.ID] = true

		row := reviewRow{Skill: sk, Level: profile.Working, Included: r.PostFormValue("include-"+field) != ""}
		level, err := profile.ParseLevel(r.PostFormValue("level-" + field))
		if err != nil || level == profile.None {
			message = fmt.Sprintf("Choose a level for %s from the list.", sk.Name)
		} else {
			row.Level = level
		}
		rows = append(rows, row)
		if row.Included {
			goal.Requirements = append(goal.Requirements, plan.Requirement{Skill: sk.ID, Target: row.Level})
		}
	}
	if message != "" {
		return goal, rows, message
	}
	if err := goal.Validate(s.graph); err != nil {
		return goal, rows, sentence(err)
	}
	return goal, rows, ""
}

func (s *Server) handleConfirmGoal(w http.ResponseWriter, r *http.Request) {
	u, ok := s.userFromPath(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	goal, rows, message := s.parseReview(r)
	if message != "" {
		s.renderReview(w, r, http.StatusUnprocessableEntity, reviewPage{
			User:   u,
			Kind:   goal.Kind,
			Label:  goal.Label,
			Source: knownSource(r.PostFormValue("source")),
			Rows:   rows,
			Error:  message,
		})
		return
	}

	err := s.store.UpdateUser(r.Context(), u.ID, func(u *store.User) error {
		u.Goal = &goal
		return nil
	})
	if err != nil {
		s.serverError(w, r, fmt.Errorf("saving goal: %w", err))
		return
	}
	http.Redirect(w, r, "/users/"+u.ID+"/gap", http.StatusSeeOther)
}

// gapRow is one requirement on the Gap page.
type gapRow struct {
	Skill  skill.Skill
	Held   profile.Level
	Target profile.Level
}

// gapPage is the data of the Gap page.
type gapPage struct {
	Title   string
	User    store.User
	Missing []gapRow
	Met     []gapRow
}

func (s *Server) handleGap(w http.ResponseWriter, r *http.Request) {
	u, ok := s.userFromPath(w, r)
	if !ok {
		return
	}
	page := gapPage{Title: "Gap", User: u}
	if u.Goal != nil {
		for _, item := range plan.Gap(u.Profile, *u.Goal) {
			sk, ok := s.graph.Lookup(item.Skill)
			if !ok {
				// A stored skill that left the graph is not shown.
				continue
			}
			row := gapRow{Skill: sk, Held: item.Held, Target: item.Target}
			if item.Met() {
				page.Met = append(page.Met, row)
			} else {
				page.Missing = append(page.Missing, row)
			}
		}
		byName := func(a, b gapRow) int {
			return cmp.Compare(strings.ToLower(a.Skill.Name), strings.ToLower(b.Skill.Name))
		}
		slices.SortFunc(page.Missing, byName)
		slices.SortFunc(page.Met, byName)
	}
	s.render(w, r, http.StatusOK, "gap", page)
}
