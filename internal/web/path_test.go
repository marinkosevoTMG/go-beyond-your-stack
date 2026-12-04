package web

import (
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const juniorPath = "/users/junior-frontend-developer/path"

// stepRE finds each step of a Path page: its status and its skill.
var stepRE = regexp.MustCompile(`(?s)<li class="step (\w+)".*?<strong>(.*?)</strong>`)

// pathSteps returns the steps of a Path page as "skill:status", in order.
func pathSteps(body string) []string {
	var steps []string
	for _, m := range stepRE.FindAllStringSubmatch(body, -1) {
		steps = append(steps, m[2]+":"+m[1])
	}
	return steps
}

func TestPathPageShowsOrderedStepsWithStatus(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	rec := get(t, h, juniorPath)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	// Roots by name first, then the children of JavaScript by name. HTML
	// and CSS are already at their targets.
	want := "CSS:done, Git:next, HTML:done, JavaScript:later, React.js:later, TypeScript:later"
	if got := strings.Join(pathSteps(body), ", "); got != want {
		t.Errorf("steps = %s\n      want %s", got, want)
	}
	for _, text := range []string{
		"2 of 6 steps done",
		"self-assessed",
		"Frontend developer (React)",
		"builds on JavaScript",
	} {
		if !strings.Contains(body, text) {
			t.Errorf("the Path page does not say %q", text)
		}
	}
	if strings.Contains(body, "requires") {
		t.Error("the Path page claims that a skill requires another")
	}
}

func TestMarkStepDoneRaisesTheProfileLevel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	h := newTestHandler(t, path)

	// Git is held at basic with 1 year and required at working.
	rec := postForm(t, h, juniorPath+"/steps/"+skillID(t, "Git")+"/done", nil)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusSeeOther, rec.Body)
	}
	if loc := rec.Header().Get("Location"); loc != juniorPath {
		t.Errorf("redirect to %q, want the Path page", loc)
	}

	// A second handler on the same file stands in for a restarted service.
	h = newTestHandler(t, path)
	body := get(t, h, juniorPath).Body.String()
	want := "CSS:done, Git:done, HTML:done, JavaScript:next, React.js:later, TypeScript:later"
	if got := strings.Join(pathSteps(body), ", "); got != want {
		t.Errorf("steps = %s\n      want %s", got, want)
	}
	if !strings.Contains(body, "3 of 6 steps done") {
		t.Error("the progress count did not go up")
	}

	held := heldTable(t, get(t, h, "/users/junior-frontend-developer/profile").Body.String())
	row := held[strings.Index(held, "Git"):]
	row = row[:strings.Index(row, "</tr>")]
	if !strings.Contains(row, `<option value="working" selected>`) || !strings.Contains(row, `value="1"`) {
		t.Errorf("the profile does not hold Git at working with its 1 year kept: %s", row)
	}
}

func TestMarkDoneAddsASkillThatWasNotHeld(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	rec := postForm(t, h, juniorPath+"/steps/"+skillID(t, "TypeScript")+"/done", nil)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusSeeOther)
	}
	held := heldTable(t, get(t, h, "/users/junior-frontend-developer/profile").Body.String())
	if !strings.Contains(held, "TypeScript") {
		t.Error("marking the TypeScript step done did not add TypeScript to the profile")
	}
}

func TestLoweringTheProfileLevelReopensTheStep(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	// HTML starts as done: held at working, required at working.
	rec := postForm(t, h, "/users/junior-frontend-developer/profile/skills/"+skillID(t, "HTML"),
		url.Values{"level": {"basic"}, "years": {"2"}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("lowering the level: status = %d", rec.Code)
	}

	steps := strings.Join(pathSteps(get(t, h, juniorPath).Body.String()), ", ")
	if !strings.Contains(steps, "HTML:later") && !strings.Contains(steps, "HTML:next") {
		t.Errorf("the HTML step did not reopen: %s", steps)
	}
}

func TestPathPageSaysWhenEverythingIsDone(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
	for _, name := range []string{"Git", "JavaScript", "React.js", "TypeScript"} {
		if rec := postForm(t, h, juniorPath+"/steps/"+skillID(t, name)+"/done", nil); rec.Code != http.StatusSeeOther {
			t.Fatalf("marking %s done: status = %d", name, rec.Code)
		}
	}

	body := get(t, h, juniorPath).Body.String()

	if !strings.Contains(body, "6 of 6 steps done") || !strings.Contains(body, "You have reached this goal") {
		t.Error("the Path page does not say that the goal is reached")
	}
	if strings.Contains(body, "/done\"") {
		t.Error("a finished path still offers to mark a step done")
	}
}

func TestPathPageWithoutAGoal(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
	rec := get(t, h, "/users/new-user/path")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "No goal yet") {
		t.Errorf("status = %d; the page should say that there is no goal yet", rec.Code)
	}
}

func TestPathRequestsWithoutATargetAre404(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
	if rec := get(t, h, "/users/nobody/path"); rec.Code != http.StatusNotFound {
		t.Errorf("path of an unknown user: status = %d, want 404", rec.Code)
	}
	for name, target := range map[string]string{
		"step of a skill the goal does not include": juniorPath + "/steps/" + skillID(t, "Docker") + "/done",
		"step of a skill that is not in the graph":  juniorPath + "/steps/99999/done",
		"step for a user without a goal":            "/users/new-user/path/steps/" + skillID(t, "Git") + "/done",
		"step for an unknown user":                  "/users/nobody/path/steps/" + skillID(t, "Git") + "/done",
	} {
		if rec := postForm(t, h, target, nil); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404", name, rec.Code)
		}
	}
}
