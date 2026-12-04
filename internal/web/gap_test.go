package web

import (
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

// The junior frontend developer starts with a seeded goal that requires
// HTML, CSS, JavaScript, TypeScript, React.js and Git.
const juniorGap = "/users/junior-frontend-developer/gap"

func TestAddRequirementOnTheGapPage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	h := newTestHandler(t, path)

	rec := postForm(t, h, juniorGap+"/skills", url.Values{"skill": {"jest"}, "level": {"basic"}})

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusSeeOther, rec.Body)
	}
	if loc := rec.Header().Get("Location"); loc != juniorGap {
		t.Errorf("redirect to %q, want the Gap page", loc)
	}
	// A second handler on the same file stands in for a restarted service.
	missing := section(get(t, newTestHandler(t, path), juniorGap).Body.String(), "missing")
	if !strings.Contains(missing, "Jest") {
		t.Errorf("Jest is not among the missing skills after adding it: %s", missing)
	}
}

func TestRelevelRequirementOnTheGapPage(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
	// HTML is held at working and required at working: met.
	if met := section(get(t, h, juniorGap).Body.String(), "met"); !strings.Contains(met, "HTML") {
		t.Fatal("HTML does not start as met")
	}

	rec := postForm(t, h, juniorGap+"/skills/"+skillID(t, "HTML"), url.Values{"level": {"advanced"}})

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusSeeOther, rec.Body)
	}
	body := get(t, h, juniorGap).Body.String()
	if !strings.Contains(section(body, "missing"), "HTML") || strings.Contains(section(body, "met"), "HTML") {
		t.Error("raising the target of HTML above the held level did not move it to the missing skills")
	}
}

func TestRemoveRequirementOnTheGapPage(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	rec := postForm(t, h, juniorGap+"/skills/"+skillID(t, "React.js")+"/remove", nil)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusSeeOther)
	}
	body := get(t, h, juniorGap).Body.String()
	if strings.Contains(section(body, "missing"), "React.js") {
		t.Error("React.js is still required after removing it")
	}
	if !strings.Contains(section(body, "missing"), "TypeScript") {
		t.Error("removing React.js also removed other requirements")
	}
}

func TestGapEditsRejectInvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		target  func(t *testing.T) string
		form    url.Values
		wantMsg string
	}{
		{
			name:    "add an unknown skill",
			target:  func(*testing.T) string { return juniorGap + "/skills" },
			form:    url.Values{"skill": {"Cobol"}, "level": {"basic"}},
			wantMsg: "is not in the skill graph",
		},
		{
			name:    "add without a skill",
			target:  func(*testing.T) string { return juniorGap + "/skills" },
			form:    url.Values{"skill": {" "}, "level": {"basic"}},
			wantMsg: "Choose a skill",
		},
		{
			name:    "add a skill that is already required",
			target:  func(*testing.T) string { return juniorGap + "/skills" },
			form:    url.Values{"skill": {"Git"}, "level": {"basic"}},
			wantMsg: "Git is already part of this goal",
		},
		{
			name:    "add with an invalid level",
			target:  func(*testing.T) string { return juniorGap + "/skills" },
			form:    url.Values{"skill": {"Jest"}, "level": {"none"}},
			wantMsg: "Choose a level",
		},
		{
			name:    "re-level with an invalid level",
			target:  func(t *testing.T) string { return juniorGap + "/skills/" + skillID(t, "Git") },
			form:    url.Values{"level": {"guru"}},
			wantMsg: "Choose a level",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
			before := get(t, h, juniorGap).Body.String()

			rec := postForm(t, h, tt.target(t), tt.form)

			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
			}
			if !strings.Contains(rec.Body.String(), tt.wantMsg) {
				t.Errorf("page does not say %q", tt.wantMsg)
			}
			if after := get(t, h, juniorGap).Body.String(); after != before {
				t.Error("invalid input changed the goal")
			}
		})
	}
}

func TestRemovingTheLastRequirementIsRejected(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
	if rec := postForm(t, h, "/users/new-user/goal", reviewForm(t, "stack", "Just Git", [2]string{"Git", "basic"})); rec.Code != http.StatusSeeOther {
		t.Fatalf("setting up the goal: status = %d", rec.Code)
	}

	rec := postForm(t, h, "/users/new-user/gap/skills/"+skillID(t, "Git")+"/remove", nil)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
	if !strings.Contains(rec.Body.String(), "at least one skill") {
		t.Error("page does not say that a goal needs at least one skill")
	}
	if !strings.Contains(get(t, h, "/users/new-user/gap").Body.String(), "Git") {
		t.Error("the last requirement was removed")
	}
}

func TestGapEditsThatHaveNoTargetAre404(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
	level := url.Values{"level": {"basic"}}
	tests := []struct {
		name   string
		target string
		form   url.Values
	}{
		{"add without a goal", "/users/new-user/gap/skills", url.Values{"skill": {"Git"}, "level": {"basic"}}},
		{"add for an unknown user", "/users/nobody/gap/skills", url.Values{"skill": {"Git"}, "level": {"basic"}}},
		{"re-level a skill that is not required", juniorGap + "/skills/" + skillID(t, "Docker"), level},
		{"re-level a skill that is not in the graph", juniorGap + "/skills/99999", level},
		{"remove a skill that is not required", juniorGap + "/skills/" + skillID(t, "Docker") + "/remove", nil},
		{"remove a skill that is not a number", juniorGap + "/skills/abc/remove", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if rec := postForm(t, h, tt.target, tt.form); rec.Code != http.StatusNotFound {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
			}
		})
	}
}
