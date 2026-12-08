package web

import (
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/mapping"
)

const demoSentence = "I want to move to a backend role on a Go team, building APIs with Postgres and Docker"

// proposalRow returns the row of the Review page's table for a skill.
func proposalRow(t *testing.T, body, name string) string {
	t.Helper()
	table := section(body, "proposal")
	i := strings.Index(table, `<th scope="row">`+name)
	if i < 0 {
		return ""
	}
	start := strings.LastIndex(table[:i], "<tr")
	return table[start : i+strings.Index(table[i:], "</tr>")]
}

func TestFreeTextGoalIsMatchedByKeywords(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	rec := postForm(t, h, "/users/php-developer/goal/proposal", url.Values{"text": {demoSentence}})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "keyword matcher") {
		t.Error("the Review page does not name the keyword matcher as the source")
	}
	for _, name := range []string{"Golang", "API", "PostgreSQL", "Docker"} {
		row := proposalRow(t, body, name)
		if row == "" || !strings.Contains(row, "checked") || !strings.Contains(row, `<option value="working" selected>`) {
			t.Errorf("%s is not proposed, ticked, at level working: %s", name, row)
		}
	}
	if gap := get(t, h, "/users/php-developer/gap").Body.String(); !strings.Contains(gap, "No goal yet") {
		t.Error("a goal was saved before it was confirmed")
	}
}

func TestFreeTextProposalSuggestsParentsUnticked(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	// The PHP developer holds no SQL; PostgreSQL sits under SQL.
	body := postForm(t, h, "/users/php-developer/goal/proposal", url.Values{"text": {"Postgres and Laravel"}}).Body.String()

	sql := proposalRow(t, body, "SQL")
	if sql == "" {
		t.Fatal("SQL is not suggested as the parent of PostgreSQL")
	}
	if strings.Contains(sql, "checked") {
		t.Error("the suggested parent is ticked")
	}
	if !strings.Contains(sql, `<option value="basic" selected>`) || !strings.Contains(sql, "PostgreSQL builds on it") {
		t.Errorf("the suggestion does not show level basic and its reason: %s", sql)
	}
	// Laravel sits under PHP, which the PHP developer holds.
	if proposalRow(t, body, "PHP") != "" {
		t.Error("a parent that is already held was suggested")
	}
}

func TestCatalogueProposalSuggestsParentsToo(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	body := postForm(t, h, "/users/new-user/goal/proposal", url.Values{"catalogue": {"ai-assistant-with-retrieval"}}).Body.String()

	// OpenAI API sits under AI, which that goal does not include.
	if ai := proposalRow(t, body, "AI"); ai == "" || strings.Contains(ai, "checked") {
		t.Errorf("AI is not suggested unticked for the catalogue goal: %s", ai)
	}
}

func TestConfirmingAFreeTextProposal(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	form := reviewForm(t, "stack", "Move to a Go team",
		[2]string{"Golang", "working"}, [2]string{"Docker", "working"}, [2]string{"SQL", ""})
	form.Set("source", string(mapping.SourceMatcher))
	rec := postForm(t, h, "/users/php-developer/goal", form)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusSeeOther, rec.Body)
	}
	body := get(t, h, "/users/php-developer/gap").Body.String()
	if !strings.Contains(section(body, "missing"), "Golang") || strings.Contains(section(body, "missing")+section(body, "met"), "SQL") {
		t.Error("the confirmed goal does not hold Golang, or holds the unticked suggestion")
	}
}

func TestFreeTextGoalRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		wantMsg string
	}{
		{name: "empty", text: "   ", wantMsg: "Describe your goal"},
		{name: "too long", text: strings.Repeat("Docker ", 100), wantMsg: "at most 500 characters"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
			rec := postForm(t, h, "/users/new-user/goal/proposal", url.Values{"text": {tt.text}})
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
			}
			body := rec.Body.String()
			if !strings.Contains(body, tt.wantMsg) {
				t.Errorf("page does not say %q", tt.wantMsg)
			}
			if !strings.Contains(body, `name="text"`) {
				t.Error("the goal form is not shown again")
			}
		})
	}
}

func TestFreeTextWithoutAnySkillPointsToTheCatalogue(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))

	rec := postForm(t, h, "/users/new-user/goal/proposal", url.Values{"text": {"I would like a better job"}})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "No skills of the skill graph were found") || !strings.Contains(body, "catalogue") {
		t.Error("the page does not say that nothing matched and point to the catalogue")
	}
	if !strings.Contains(body, "I would like a better job") {
		t.Error("the typed text is not kept in the form")
	}
	if !strings.Contains(body, "Move to Go") {
		t.Error("the catalogue is not shown")
	}
}

func TestGoalTextIsShownAsTextNotMarkup(t *testing.T) {
	h := newTestHandler(t, filepath.Join(t.TempDir(), "data.json"))
	body := postForm(t, h, "/users/new-user/goal/proposal",
		url.Values{"text": {`<script>alert(1)</script> Docker`}}).Body.String()
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Error("goal text reached the page as markup")
	}
}
