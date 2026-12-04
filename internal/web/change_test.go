package web

import (
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// changeGroupRE finds one group of the change view and its list.
var changeGroupRE = regexp.MustCompile(`(?s)<h3>(\w+)</h3>\s*<ul>(.*?)</ul>`)

// changeGroups returns the change view of a Path page as group -> text.
func changeGroups(body string) map[string]string {
	view := section(body, "change")
	groups := make(map[string]string)
	for _, m := range changeGroupRE.FindAllStringSubmatch(view, -1) {
		groups[m[1]] = m[2]
	}
	return groups
}

func TestNoChangeViewBeforeAnyChange(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	// A seeded goal that was never changed.
	if body := get(t, h, juniorPath).Body.String(); section(body, "change") != "" {
		t.Error("the Path page shows a change view before any change")
	}

	// A first goal is not a change either.
	if rec := postForm(t, h, "/users/new-user/goal", reviewForm(t, "stack", "Just Git", [2]string{"Git", "basic"})); rec.Code != http.StatusSeeOther {
		t.Fatalf("setting the first goal: status = %d", rec.Code)
	}
	if body := get(t, h, "/users/new-user/path").Body.String(); section(body, "change") != "" {
		t.Error("the Path page shows a change view after the first goal")
	}
}

func TestReplacingTheGoalPartWayShowsWhatChanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	h := newTestHandler(t, path)

	// The junior frontend developer holds HTML and CSS at working (done
	// steps), JavaScript and Git at basic, and has React.js and
	// TypeScript still to learn. Finish Git first.
	if rec := postForm(t, h, juniorPath+"/steps/"+skillID(t, "Git")+"/done", nil); rec.Code != http.StatusSeeOther {
		t.Fatalf("marking Git done: status = %d", rec.Code)
	}

	// The new goal keeps HTML, JavaScript and TypeScript, raises HTML
	// above the held level, drops CSS, Git and React.js, and adds Node.js.
	rec := postForm(t, h, "/users/junior-frontend-developer/goal", reviewForm(t, "stack", "Move to Node.js",
		[2]string{"HTML", "advanced"},
		[2]string{"JavaScript", "working"},
		[2]string{"TypeScript", "basic"},
		[2]string{"Node.js", "working"},
	))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("replacing the goal: status = %d", rec.Code)
	}

	// A second handler on the same file stands in for a restarted service.
	h = newTestHandler(t, path)
	body := get(t, h, juniorPath).Body.String()
	groups := changeGroups(body)
	wants := map[string][]string{
		"Added":    {"Node.js"},
		"Dropped":  {"CSS", "Git", "React.js"},
		"Reopened": {"HTML"},
		"Kept":     {"JavaScript", "TypeScript"},
	}
	for group, skills := range wants {
		for _, name := range skills {
			if !strings.Contains(groups[group], name) {
				t.Errorf("%s does not list %s: %q", group, name, groups[group])
			}
		}
	}
	if strings.Contains(groups["Kept"], "HTML") || strings.Contains(groups["Added"], "JavaScript") {
		t.Errorf("a skill is in the wrong group: %v", groups)
	}
	if !strings.Contains(section(body, "change"), "Frontend developer (React)") {
		t.Error("the change view does not name the goal it compares with")
	}

	// CSS and Git were learned, React.js was not.
	dropped := groups["Dropped"]
	for _, name := range []string{"CSS", "Git"} {
		item := dropped[strings.Index(dropped, name):]
		item = item[:strings.Index(item, "</li>")]
		if !strings.Contains(item, "already learned") {
			t.Errorf("dropped %s is not marked as already learned: %s", name, item)
		}
	}
	react := dropped[strings.Index(dropped, "React.js"):]
	if strings.Contains(react[:strings.Index(react, "</li>")], "already learned") {
		t.Error("dropped React.js is marked as already learned")
	}

	// Dropped skills stay in the profile.
	held := heldTable(t, get(t, h, "/users/junior-frontend-developer/profile").Body.String())
	if !strings.Contains(held, "CSS") || !strings.Contains(held, "Git") {
		t.Error("a dropped skill was removed from the profile")
	}

	// The reopened step is open again; nothing else was lost.
	steps := strings.Join(pathSteps(body), ", ")
	if want := "HTML:next, JavaScript:later, Node.js:later, TypeScript:later"; steps != want {
		t.Errorf("steps = %s\n      want %s", steps, want)
	}
}

func TestFinishedStepsStayFinishedAfterAChange(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	if rec := postForm(t, h, juniorGap+"/skills", url.Values{"skill": {"Jest"}, "level": {"basic"}}); rec.Code != http.StatusSeeOther {
		t.Fatalf("adding Jest: status = %d", rec.Code)
	}

	body := get(t, h, juniorPath).Body.String()
	steps := strings.Join(pathSteps(body), ", ")
	if !strings.Contains(steps, "CSS:done") || !strings.Contains(steps, "HTML:done") {
		t.Errorf("finished steps were lost: %s", steps)
	}
	groups := changeGroups(body)
	if !strings.Contains(groups["Added"], "Jest") || !strings.Contains(groups["Kept"], "CSS") {
		t.Errorf("change view after adding Jest: %v", groups)
	}
}

func TestGapEditsShowInTheChangeView(t *testing.T) {
	tests := []struct {
		name      string
		target    func(t *testing.T) string
		form      url.Values
		wantGroup string
		wantSkill string
	}{
		{
			name:      "removing a skill",
			target:    func(t *testing.T) string { return juniorGap + "/skills/" + skillID(t, "React.js") + "/remove" },
			wantGroup: "Dropped", wantSkill: "React.js",
		},
		{
			name:      "raising the target of a finished step",
			target:    func(t *testing.T) string { return juniorGap + "/skills/" + skillID(t, "CSS") },
			form:      url.Values{"level": {"advanced"}},
			wantGroup: "Reopened", wantSkill: "CSS",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
			if rec := postForm(t, h, tt.target(t), tt.form); rec.Code != http.StatusSeeOther {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusSeeOther)
			}
			groups := changeGroups(get(t, h, juniorPath).Body.String())
			if !strings.Contains(groups[tt.wantGroup], tt.wantSkill) {
				t.Errorf("%s does not list %s: %v", tt.wantGroup, tt.wantSkill, groups)
			}
		})
	}
}

func TestOnlyTheLastChangeIsRemembered(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
	for _, name := range []string{"Jest", "Vite"} {
		if rec := postForm(t, h, juniorGap+"/skills", url.Values{"skill": {name}, "level": {"basic"}}); rec.Code != http.StatusSeeOther {
			t.Fatalf("adding %s: status = %d", name, rec.Code)
		}
	}

	groups := changeGroups(get(t, h, juniorPath).Body.String())

	if !strings.Contains(groups["Added"], "Vite") || strings.Contains(groups["Added"], "Jest") {
		t.Errorf("Added should list only the last change, Vite: %q", groups["Added"])
	}
}

func TestChangeViewCanBeDismissed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	h := newTestHandler(t, path)
	if rec := postForm(t, h, juniorGap+"/skills", url.Values{"skill": {"Jest"}, "level": {"basic"}}); rec.Code != http.StatusSeeOther {
		t.Fatalf("adding Jest: status = %d", rec.Code)
	}

	rec := postForm(t, h, juniorPath+"/change/dismiss", nil)

	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != juniorPath {
		t.Fatalf("status = %d, redirect to %q", rec.Code, rec.Header().Get("Location"))
	}
	body := get(t, newTestHandler(t, path), juniorPath).Body.String()
	if section(body, "change") != "" {
		t.Error("the change view is still shown after dismissing it")
	}
	if !strings.Contains(strings.Join(pathSteps(body), ", "), "Jest") {
		t.Error("dismissing the change view undid the change")
	}
	if rec := postForm(t, h, "/users/nobody/path/change/dismiss", nil); rec.Code != http.StatusNotFound {
		t.Errorf("dismiss for an unknown user: status = %d, want 404", rec.Code)
	}
}

func TestGapPagePointsToTheChangeView(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
	if rec := postForm(t, h, juniorGap+"/skills", url.Values{"skill": {"Jest"}, "level": {"basic"}}); rec.Code != http.StatusSeeOther {
		t.Fatalf("adding Jest: status = %d", rec.Code)
	}
	if body := get(t, h, juniorGap).Body.String(); !strings.Contains(body, "See what changed") {
		t.Error("the Gap page does not point to the change view after a change")
	}
}
