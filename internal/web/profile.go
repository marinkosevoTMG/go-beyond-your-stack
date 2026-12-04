package web

import (
	"cmp"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/profile"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/store"
)

// maxFormBytes bounds the size of a posted form.
const maxFormBytes = 16 << 10

// errNotHeld is returned by a profile change that targets a skill the
// user does not hold.
var errNotHeld = errors.New("skill is not held")

// heldRow is one held skill as the Profile page shows it.
type heldRow struct {
	Skill skill.Skill
	Level profile.Level
	Years int
}

// heldForm carries what was typed into the add form, so that a rejected
// form can be shown again as it was.
type heldForm struct {
	Skill string
	Level string
	Years string
}

// profilePage is the data of the Profile page.
type profilePage struct {
	Title  string
	User   store.User
	Rows   []heldRow
	Skills []skill.Skill
	Levels []profile.Level
	Form   heldForm
	Error  string
}

// userFromPath loads the user named in the request path. When it returns
// false, the response has already been written.
func (s *Server) userFromPath(w http.ResponseWriter, r *http.Request) (store.User, bool) {
	u, err := s.store.User(r.Context(), r.PathValue("user"))
	switch {
	case errors.Is(err, store.ErrUserNotFound):
		s.notFound(w, r, "There is no such user.")
		return store.User{}, false
	case err != nil:
		s.serverError(w, r, fmt.Errorf("loading user: %w", err))
		return store.User{}, false
	}
	return u, true
}

// skillFromPath returns the skill named in the request path, if it is a
// skill of the graph.
func (s *Server) skillFromPath(r *http.Request) (skill.Skill, bool) {
	n, err := strconv.Atoi(r.PathValue("skill"))
	if err != nil {
		return skill.Skill{}, false
	}
	return s.graph.Lookup(skill.ID(n))
}

func (s *Server) handleProfile(w http.ResponseWriter, r *http.Request) {
	u, ok := s.userFromPath(w, r)
	if !ok {
		return
	}
	s.renderProfile(w, r, http.StatusOK, u, heldForm{}, "")
}

// renderProfile shows the Profile page. A non-empty message is shown as
// an input error above the forms.
func (s *Server) renderProfile(w http.ResponseWriter, r *http.Request, status int, u store.User, form heldForm, message string) {
	rows := make([]heldRow, 0, len(u.Profile.Held))
	for _, h := range u.Profile.Held {
		sk, ok := s.graph.Lookup(h.Skill)
		if !ok {
			// A stored skill that left the graph is not shown.
			continue
		}
		rows = append(rows, heldRow{Skill: sk, Level: h.Level, Years: h.Years})
	}
	slices.SortFunc(rows, func(a, b heldRow) int {
		return cmp.Compare(strings.ToLower(a.Skill.Name), strings.ToLower(b.Skill.Name))
	})

	s.render(w, r, status, "profile", profilePage{
		Title:  "Profile",
		User:   u,
		Rows:   rows,
		Skills: s.graph.All(),
		Levels: profile.HeldLevels(),
		Form:   form,
		Error:  message,
	})
}

// parseLevelAndYears reads the two fields every held-skill form has. The
// returned message is empty when both are valid, and is safe to show.
func parseLevelAndYears(r *http.Request) (level profile.Level, years int, message string) {
	level, err := profile.ParseLevel(r.PostFormValue("level"))
	if err != nil {
		return 0, 0, "Choose a level from the list."
	}
	years, err = strconv.Atoi(strings.TrimSpace(r.PostFormValue("years")))
	if err != nil {
		return 0, 0, "Years of experience must be a whole number."
	}
	return level, years, ""
}

// sentence turns an error from the profile package, which is written for
// users, into a sentence for the page.
func sentence(err error) string {
	msg := err.Error()
	return strings.ToUpper(msg[:1]) + msg[1:] + "."
}

func (s *Server) handleAddHeld(w http.ResponseWriter, r *http.Request) {
	u, ok := s.userFromPath(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	form := heldForm{
		Skill: strings.TrimSpace(r.PostFormValue("skill")),
		Level: r.PostFormValue("level"),
		Years: r.PostFormValue("years"),
	}
	reject := func(message string) {
		s.renderProfile(w, r, http.StatusUnprocessableEntity, u, form, message)
	}

	if form.Skill == "" {
		reject("Choose a skill to add.")
		return
	}
	sk, ok := s.graph.ByName(form.Skill)
	if !ok {
		reject(fmt.Sprintf("%q is not in the skill graph. Choose a skill from the list.", form.Skill))
		return
	}
	level, years, message := parseLevelAndYears(r)
	if message != "" {
		reject(message)
		return
	}

	held := profile.Held{Skill: sk.ID, Level: level, Years: years}
	// Set is tried on the copy first: its errors are about the input.
	if err := u.Profile.Set(held); err != nil {
		reject(sentence(err))
		return
	}
	err := s.store.UpdateUser(r.Context(), u.ID, func(u *store.User) error {
		return u.Profile.Set(held)
	})
	if err != nil {
		s.serverError(w, r, fmt.Errorf("adding held skill: %w", err))
		return
	}
	s.redirectToProfile(w, r, u)
}

func (s *Server) handleEditHeld(w http.ResponseWriter, r *http.Request) {
	u, ok := s.userFromPath(w, r)
	if !ok {
		return
	}
	sk, ok := s.skillFromPath(r)
	if !ok || u.Profile.Level(sk.ID) == profile.None {
		s.notFound(w, r, "This user does not hold that skill.")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	level, years, message := parseLevelAndYears(r)
	if message != "" {
		s.renderProfile(w, r, http.StatusUnprocessableEntity, u, heldForm{}, message)
		return
	}

	held := profile.Held{Skill: sk.ID, Level: level, Years: years}
	if err := u.Profile.Set(held); err != nil {
		s.renderProfile(w, r, http.StatusUnprocessableEntity, u, heldForm{}, sentence(err))
		return
	}
	err := s.store.UpdateUser(r.Context(), u.ID, func(u *store.User) error {
		if u.Profile.Level(sk.ID) == profile.None {
			return errNotHeld
		}
		return u.Profile.Set(held)
	})
	s.finishHeldChange(w, r, u, err)
}

func (s *Server) handleRemoveHeld(w http.ResponseWriter, r *http.Request) {
	u, ok := s.userFromPath(w, r)
	if !ok {
		return
	}
	sk, ok := s.skillFromPath(r)
	if !ok {
		s.notFound(w, r, "This user does not hold that skill.")
		return
	}
	err := s.store.UpdateUser(r.Context(), u.ID, func(u *store.User) error {
		if !u.Profile.Remove(sk.ID) {
			return errNotHeld
		}
		return nil
	})
	s.finishHeldChange(w, r, u, err)
}

// finishHeldChange answers a change to a held skill: back to the profile
// when it worked, 404 when the skill was not held, an error page otherwise.
func (s *Server) finishHeldChange(w http.ResponseWriter, r *http.Request, u store.User, err error) {
	switch {
	case errors.Is(err, errNotHeld):
		s.notFound(w, r, "This user does not hold that skill.")
	case err != nil:
		s.serverError(w, r, fmt.Errorf("changing held skill: %w", err))
	default:
		s.redirectToProfile(w, r, u)
	}
}

// redirectToProfile sends the browser back to the Profile page after a
// change, so that a reload does not post the form again.
func (s *Server) redirectToProfile(w http.ResponseWriter, r *http.Request, u store.User) {
	http.Redirect(w, r, "/users/"+u.ID+"/profile", http.StatusSeeOther)
}
