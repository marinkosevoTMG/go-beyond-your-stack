package catalogue

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/plan"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
)

func smallGraph(t *testing.T) *skill.Graph {
	t.Helper()
	g, err := skill.Parse(strings.NewReader(`[
		{"id": 1, "name": "Git", "parent_id": null},
		{"id": 2, "name": "Golang", "parent_id": null}
	]`))
	if err != nil {
		t.Fatalf("skill.Parse() error = %v", err)
	}
	return g
}

func TestParse(t *testing.T) {
	const entry = `{"id": "move-to-go", "kind": "stack", "label": "Move to Go",
		"requirements": [{"skill": "golang", "level": "working"}, {"skill": "Git", "level": "basic"}]}`

	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{name: "valid", input: `[` + entry + `]`},
		{name: "not JSON", input: `[`, wantErr: "decoding catalogue"},
		{name: "empty", input: `[]`, wantErr: "no goals"},
		{name: "duplicate ID", input: `[` + entry + `,` + entry + `]`, wantErr: `goal "move-to-go": duplicate ID`},
		{name: "empty ID", input: `[{"id": "", "kind": "stack", "label": "x", "requirements": []}]`, wantErr: "empty ID"},
		{
			name:    "unknown skill",
			input:   `[{"id": "a", "kind": "stack", "label": "A", "requirements": [{"skill": "Cobol", "level": "basic"}]}]`,
			wantErr: `goal "a": skill "Cobol" is not in the skill graph`,
		},
		{
			name:    "unknown level",
			input:   `[{"id": "a", "kind": "stack", "label": "A", "requirements": [{"skill": "Git", "level": "guru"}]}]`,
			wantErr: `unknown level "guru"`,
		},
		{
			name:    "level none",
			input:   `[{"id": "a", "kind": "stack", "label": "A", "requirements": [{"skill": "Git", "level": "none"}]}]`,
			wantErr: `goal "a": target level of Git`,
		},
		{
			name:    "unknown kind",
			input:   `[{"id": "a", "kind": "hobby", "label": "A", "requirements": [{"skill": "Git", "level": "basic"}]}]`,
			wantErr: `goal "a": goal kind`,
		},
		{
			name:    "skill twice",
			input:   `[{"id": "a", "kind": "stack", "label": "A", "requirements": [{"skill": "Git", "level": "basic"}, {"skill": "git", "level": "working"}]}]`,
			wantErr: "more than once",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := Parse(strings.NewReader(tt.input), smallGraph(t))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Parse() error = %v, want one containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			e, ok := c.Lookup("move-to-go")
			if !ok || e.Goal.Label != "Move to Go" || len(e.Goal.Requirements) != 2 || e.Goal.Requirements[0].Skill != 2 {
				t.Errorf("Lookup(move-to-go) = %+v, %t", e, ok)
			}
			if _, ok := c.Lookup("nope"); ok {
				t.Error("Lookup(nope) found a goal")
			}
		})
	}
}

func TestBuiltInCatalogueHasTwoGoalsOfEachKind(t *testing.T) {
	f, err := os.Open(filepath.Join("..", "..", "skills.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	graph, err := skill.Parse(f)
	if err != nil {
		t.Fatal(err)
	}

	c, err := Load(graph)
	if err != nil {
		t.Fatalf("the built-in catalogue is invalid: %v", err)
	}
	perKind := make(map[plan.Kind]int)
	for _, e := range c.Entries() {
		perKind[e.Goal.Kind]++
	}
	for _, k := range plan.Kinds() {
		if perKind[k] != 2 {
			t.Errorf("the catalogue has %d goals of kind %q, want 2", perKind[k], k)
		}
	}
}
