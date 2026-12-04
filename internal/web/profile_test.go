package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

// postForm sends a form the way a browser would.
func postForm(t *testing.T, h http.Handler, target string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// heldTable returns the part of a Profile page that lists the held
// skills, without the list of all skills offered for adding.
func heldTable(t *testing.T, body string) string {
	t.Helper()
	start := strings.Index(body, `<table id="held"`)
	if start < 0 {
		return ""
	}
	end := strings.Index(body[start:], "</table>")
	if end < 0 {
		t.Fatal("held table is not closed")
	}
	return body[start : start+end]
}

func TestUsersPageLinksToProfiles(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
	if body := get(t, h, "/").Body.String(); !strings.Contains(body, `href="/users/php-developer/profile"`) {
		t.Error("the Users page has no link to the PHP developer's profile")
	}
}

func TestProfilePageShowsHeldSkills(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	rec := get(t, h, "/users/php-developer/profile")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	held := heldTable(t, body)
	for _, want := range []string{"PHP", "Laravel", "MySQL", "Git", "Docker"} {
		if !strings.Contains(held, want) {
			t.Errorf("held skills do not include %q", want)
		}
	}
	if strings.Contains(held, "PostgreSQL") {
		t.Error("held skills include PostgreSQL, which the PHP developer does not hold")
	}
	if !strings.Contains(body, `<option value="PostgreSQL">`) {
		t.Error("the page does not offer PostgreSQL for adding")
	}
}

func TestProfileUnknownUserOrSkillIs404(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
	ok := url.Values{"level": {"basic"}, "years": {"1"}}
	tests := []struct {
		name string
		rec  *httptest.ResponseRecorder
	}{
		{"profile of an unknown user", get(t, h, "/users/nobody/profile")},
		{"add for an unknown user", postForm(t, h, "/users/nobody/profile/skills", url.Values{"skill": {"Git"}, "level": {"basic"}, "years": {"1"}})},
		{"edit a skill that is not a number", postForm(t, h, "/users/php-developer/profile/skills/abc", ok)},
		{"edit a skill that is not in the graph", postForm(t, h, "/users/php-developer/profile/skills/99999", ok)},
		{"edit a skill that is not held", postForm(t, h, "/users/php-developer/profile/skills/14", ok)},
		{"remove a skill that is not held", postForm(t, h, "/users/php-developer/profile/skills/14/remove", nil)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.rec.Code != http.StatusNotFound {
				t.Errorf("status = %d, want %d", tt.rec.Code, http.StatusNotFound)
			}
		})
	}
}

func TestAddHeldSkill(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	h := newTestHandler(t, path)

	rec := postForm(t, h, "/users/new-user/profile/skills",
		url.Values{"skill": {"postgresql"}, "level": {"working"}, "years": {"3"}})

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusSeeOther, rec.Body)
	}
	if loc := rec.Header().Get("Location"); loc != "/users/new-user/profile" {
		t.Errorf("redirect to %q, want the profile", loc)
	}

	// A second handler on the same file stands in for a restarted service.
	held := heldTable(t, get(t, newTestHandler(t, path), "/users/new-user/profile").Body.String())
	if !strings.Contains(held, "PostgreSQL") || !strings.Contains(held, `value="3"`) {
		t.Errorf("after a restart the held skills do not show PostgreSQL with 3 years: %s", held)
	}
}

func TestAddHeldSkillRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		form    url.Values
		wantMsg string
	}{
		{"unknown skill", url.Values{"skill": {"Cobol"}, "level": {"basic"}, "years": {"1"}}, "is not in the skill graph"},
		{"no skill", url.Values{"skill": {""}, "level": {"basic"}, "years": {"1"}}, "Choose a skill"},
		{"unknown level", url.Values{"skill": {"Git"}, "level": {"guru"}, "years": {"1"}}, "Choose a level"},
		{"level none", url.Values{"skill": {"Git"}, "level": {"none"}, "years": {"1"}}, "Level must be"},
		{"years not a number", url.Values{"skill": {"Git"}, "level": {"basic"}, "years": {"many"}}, "whole number"},
		{"negative years", url.Values{"skill": {"Git"}, "level": {"basic"}, "years": {"-1"}}, "Years must be between"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

			rec := postForm(t, h, "/users/new-user/profile/skills", tt.form)

			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
			}
			body := rec.Body.String()
			if !strings.Contains(body, tt.wantMsg) {
				t.Errorf("page does not say %q", tt.wantMsg)
			}
			if !strings.Contains(body, `action="/users/new-user/profile/skills"`) {
				t.Error("the form is not shown again")
			}
			if held := heldTable(t, get(t, h, "/users/new-user/profile").Body.String()); held != "" {
				t.Errorf("invalid input was saved: %s", held)
			}
		})
	}
}

func TestEditHeldSkill(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
	const docker = "13"

	rec := postForm(t, h, "/users/php-developer/profile/skills/"+docker,
		url.Values{"level": {"working"}, "years": {"2"}})

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusSeeOther, rec.Body)
	}
	held := heldTable(t, get(t, h, "/users/php-developer/profile").Body.String())
	row := held[strings.Index(held, "Docker"):]
	row = row[:strings.Index(row, "</tr>")]
	if !strings.Contains(row, `<option value="working" selected>`) || !strings.Contains(row, `value="2"`) {
		t.Errorf("Docker row does not show working level and 2 years: %s", row)
	}
}

func TestEditHeldSkillRejectsInvalidInput(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	rec := postForm(t, h, "/users/php-developer/profile/skills/13",
		url.Values{"level": {"working"}, "years": {"999"}})

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
	if !strings.Contains(rec.Body.String(), "Years must be between") {
		t.Error("page does not say what is wrong with the years")
	}
}

func TestRemoveHeldSkill(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	rec := postForm(t, h, "/users/php-developer/profile/skills/13/remove", nil)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusSeeOther)
	}
	held := heldTable(t, get(t, h, "/users/php-developer/profile").Body.String())
	if strings.Contains(held, "Docker") {
		t.Error("Docker is still held after removing it")
	}
	if !strings.Contains(held, "Laravel") {
		t.Error("removing Docker also removed other skills")
	}
}
