package web

import (
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// skillID returns the ID of a skill of the kit's graph as form text.
func skillID(t *testing.T, name string) string {
	t.Helper()
	sk, ok := testGraph(t).ByName(name)
	if !ok {
		t.Fatalf("skill %q is not in the graph", name)
	}
	return strconv.Itoa(int(sk.ID))
}

// reviewForm builds the form a Review page posts. Each requirement is a
// skill name and a level; an empty level leaves the skill unticked.
func reviewForm(t *testing.T, kind, label string, reqs ...[2]string) url.Values {
	t.Helper()
	form := url.Values{"kind": {kind}, "label": {label}}
	for _, r := range reqs {
		id := skillID(t, r[0])
		form.Add("skill", id)
		if r[1] != "" {
			form.Set("include-"+id, "on")
			form.Set("level-"+id, r[1])
		} else {
			form.Set("level-"+id, "working")
		}
	}
	return form
}

// section returns the part of a page inside the element with the given ID.
func section(body, id string) string {
	start := strings.Index(body, `id="`+id+`"`)
	if start < 0 {
		return ""
	}
	rest := body[start:]
	for _, closing := range []string{"</table>", "</section>"} {
		if end := strings.Index(rest, closing); end >= 0 {
			return rest[:end]
		}
	}
	return rest
}

func TestGoalPageListsTheCatalogue(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	rec := get(t, h, "/users/new-user/goal")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	for _, label := range []string{
		"Backend developer (Go)", "Frontend developer (React)",
		"REST API with a relational database", "AI assistant with retrieval",
		"Move to Go", "Move to TypeScript and Node.js",
	} {
		if !strings.Contains(body, label) {
			t.Errorf("the Goal page does not list %q", label)
		}
	}
	if !strings.Contains(body, "No goal yet") {
		t.Error("the Goal page does not say that the new user has no goal")
	}
}

func TestPickingACatalogueGoalShowsTheReviewAndSavesNothing(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	rec := postForm(t, h, "/users/new-user/goal/proposal", url.Values{"catalogue": {"move-to-go"}})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	for _, want := range []string{"Move to Go", "Golang", "PostgreSQL", "catalogue", `action="/users/new-user/goal"`} {
		if !strings.Contains(body, want) {
			t.Errorf("the Review page does not contain %q", want)
		}
	}
	if gap := get(t, h, "/users/new-user/gap").Body.String(); !strings.Contains(gap, "No goal yet") {
		t.Error("a goal was saved before it was confirmed")
	}
}

func TestProposalForUnknownCatalogueGoalIs404(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
	rec := postForm(t, h, "/users/new-user/goal/proposal", url.Values{"catalogue": {"no-such-goal"}})
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestConfirmingAGoalShowsTheGap(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	h := newTestHandler(t, path)

	// The PHP developer holds Git at working, Docker at basic, no Golang.
	rec := postForm(t, h, "/users/php-developer/goal", reviewForm(t, "stack", "Move to Go",
		[2]string{"Golang", "working"},
		[2]string{"Docker", "advanced"}, // re-levelled on the Review page
		[2]string{"Git", "basic"},
		[2]string{"Microservices", ""}, // unticked on the Review page
	))

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusSeeOther, rec.Body)
	}
	if loc := rec.Header().Get("Location"); loc != "/users/php-developer/gap" {
		t.Errorf("redirect to %q, want the Gap page", loc)
	}

	// A second handler on the same file stands in for a restarted service.
	body := get(t, newTestHandler(t, path), "/users/php-developer/gap").Body.String()
	if !strings.Contains(body, "Move to Go") {
		t.Error("the Gap page does not name the goal")
	}
	missing, met := section(body, "missing"), section(body, "met")
	for _, want := range []string{"Golang", "Docker"} {
		if !strings.Contains(missing, want) {
			t.Errorf("missing skills do not include %q: %s", want, missing)
		}
	}
	if !strings.Contains(met, "Git") {
		t.Errorf("met skills do not include Git: %s", met)
	}
	// The whole page also offers every skill for adding, so look only at
	// the two tables.
	if strings.Contains(missing+met, "Microservices") {
		t.Error("the unticked skill became a requirement")
	}
	// Docker: held at basic, target raised to advanced on the Review page.
	docker := missing[strings.Index(missing, "Docker"):]
	docker = docker[:strings.Index(docker, "</tr>")]
	if !strings.Contains(docker, "basic") || !strings.Contains(docker, "advanced") {
		t.Errorf("Docker row does not show held basic and target advanced: %s", docker)
	}
}

func TestConfirmingANewGoalReplacesTheOldOne(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	// The junior frontend developer starts with a seeded goal.
	if body := get(t, h, "/users/junior-frontend-developer/gap").Body.String(); !strings.Contains(body, "Frontend developer (React)") {
		t.Fatal("the seeded goal is not shown on the Gap page")
	}

	rec := postForm(t, h, "/users/junior-frontend-developer/goal",
		reviewForm(t, "project", "Small API", [2]string{"REST API", "basic"}))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusSeeOther)
	}

	body := get(t, h, "/users/junior-frontend-developer/gap").Body.String()
	if !strings.Contains(body, "Small API") || strings.Contains(body, "Frontend developer (React)") {
		t.Error("the new goal did not replace the old one")
	}
	if strings.Contains(section(body, "missing")+section(body, "met"), "React.js") {
		t.Error("a requirement of the old goal is still on the Gap page")
	}
}

func TestTamperedReviewFormIsRejected(t *testing.T) {
	git := func(t *testing.T) string { return skillID(t, "Git") }
	tests := []struct {
		name    string
		form    func(t *testing.T) url.Values
		wantMsg string
	}{
		{
			name: "unknown skill",
			form: func(t *testing.T) url.Values {
				return url.Values{"kind": {"stack"}, "label": {"X"}, "skill": {"99999"}, "include-99999": {"on"}, "level-99999": {"basic"}}
			},
			wantMsg: "not in the skill graph",
		},
		{
			name: "skill that is not a number",
			form: func(t *testing.T) url.Values {
				return url.Values{"kind": {"stack"}, "label": {"X"}, "skill": {"git"}, "include-git": {"on"}, "level-git": {"basic"}}
			},
			wantMsg: "not in the skill graph",
		},
		{
			name: "bad level",
			form: func(t *testing.T) url.Values {
				return url.Values{"kind": {"stack"}, "label": {"X"}, "skill": {git(t)}, "include-" + git(t): {"on"}, "level-" + git(t): {"guru"}}
			},
			wantMsg: "Choose a level",
		},
		{
			name: "level none",
			form: func(t *testing.T) url.Values {
				return url.Values{"kind": {"stack"}, "label": {"X"}, "skill": {git(t)}, "include-" + git(t): {"on"}, "level-" + git(t): {"none"}}
			},
			wantMsg: "Choose a level",
		},
		{
			name: "duplicate skill",
			form: func(t *testing.T) url.Values {
				return url.Values{"kind": {"stack"}, "label": {"X"}, "skill": {git(t), git(t)}, "include-" + git(t): {"on"}, "level-" + git(t): {"basic"}}
			},
			wantMsg: "more than once",
		},
		{
			name: "nothing ticked",
			form: func(t *testing.T) url.Values {
				return reviewForm(t, "stack", "X", [2]string{"Git", ""})
			},
			wantMsg: "at least one skill",
		},
		{
			name: "unknown kind",
			form: func(t *testing.T) url.Values {
				return reviewForm(t, "hobby", "X", [2]string{"Git", "basic"})
			},
			wantMsg: "kind must be",
		},
		{
			name: "empty label",
			form: func(t *testing.T) url.Values {
				return reviewForm(t, "stack", " ", [2]string{"Git", "basic"})
			},
			wantMsg: "label must have",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

			rec := postForm(t, h, "/users/new-user/goal", tt.form(t))

			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
			}
			if body := rec.Body.String(); !strings.Contains(body, tt.wantMsg) {
				t.Errorf("page does not say %q", tt.wantMsg)
			}
			if gap := get(t, h, "/users/new-user/gap").Body.String(); !strings.Contains(gap, "No goal yet") {
				t.Error("a rejected form was saved")
			}
		})
	}
}

func TestGoalPagesForUnknownUserAre404(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
	for _, target := range []string{"/users/nobody/goal", "/users/nobody/gap"} {
		if rec := get(t, h, target); rec.Code != http.StatusNotFound {
			t.Errorf("GET %s: status = %d, want %d", target, rec.Code, http.StatusNotFound)
		}
	}
	for _, target := range []string{"/users/nobody/goal", "/users/nobody/goal/proposal"} {
		if rec := postForm(t, h, target, url.Values{"catalogue": {"move-to-go"}}); rec.Code != http.StatusNotFound {
			t.Errorf("POST %s: status = %d, want %d", target, rec.Code, http.StatusNotFound)
		}
	}
}
