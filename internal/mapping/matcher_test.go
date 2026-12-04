package mapping

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/plan"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/profile"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
)

// kitGraph loads the skill graph of the challenge kit.
func kitGraph(t *testing.T) *skill.Graph {
	t.Helper()
	f, err := os.Open(filepath.Join("..", "..", "skills.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	g, err := skill.Parse(f)
	if err != nil {
		t.Fatalf("skill.Parse() error = %v", err)
	}
	return g
}

// names returns the skill names of a proposal, in order, joined by commas.
func names(t *testing.T, g *skill.Graph, p Proposal) string {
	t.Helper()
	var out []string
	for _, r := range p.Requirements {
		sk, ok := g.Lookup(r.Skill)
		if !ok {
			t.Fatalf("proposal names skill %d, which is not in the graph", r.Skill)
		}
		out = append(out, sk.Name)
	}
	return strings.Join(out, ", ")
}

func TestMatcherFindsSkills(t *testing.T) {
	g := kitGraph(t)
	m, err := NewMatcher(g)
	if err != nil {
		t.Fatalf("NewMatcher() error = %v", err)
	}

	tests := []struct {
		name string
		text string
		want string
	}{
		{name: "skill names, in the order they appear", text: "Docker first, then Kubernetes and Git", want: "Docker, Kubernetes, Git"},
		{name: "case does not matter for names", text: "i know DOCKER and postgresql", want: "Docker, PostgreSQL"},
		{name: "a skill is listed once", text: "Docker, docker and more Docker", want: "Docker"},
		{name: "alias: Go", text: "a backend role on a Go team", want: "Golang"},
		{name: "the verb go is not the language", text: "I want to go deeper into Docker", want: "Docker"},
		{name: "going is not Go", text: "Going further with Git", want: "Git"},
		{name: "alias: Postgres", text: "store it in Postgres", want: "PostgreSQL"},
		{name: "alias: k8s", text: "deploy to k8s", want: "Kubernetes"},
		{name: "alias: JS and TS", text: "from JS to TS", want: "JavaScript, TypeScript"},
		{name: "alias: React without .js", text: "a React frontend", want: "React.js"},
		{name: "alias: Node", text: "a Node backend", want: "Node.js"},
		{name: "Java is not JavaScript", text: "Java services", want: "Java"},
		{name: "JavaScript is not Java", text: "JavaScript services", want: "JavaScript"},
		{name: "names with punctuation", text: "C++, C# and .NET, with Node.js.", want: "C++, C#, .NET, Node.js"},
		{name: "a name at the end of a sentence", text: "I use Git.", want: "Git"},
		{name: "a simple plural", text: "building APIs", want: "API"},
		{name: "the longest match wins", text: "designing a REST API", want: "REST API"},
		{name: "the longest match wins, plural", text: "REST APIs for mobile apps", want: "REST API, Mobile"},
		{name: "names of several words", text: "some Machine Learning and Prompt Engineering", want: "Machine Learning, Prompt Engineering"},
		{name: "part of a longer word does not match", text: "digital gitops sqlite3x", want: ""},
		{name: "no skills at all", text: "I would like a better job", want: ""},
		{name: "empty text", text: "", want: ""},
		{
			name: "the demo sentence",
			text: "I want to move to a backend role on a Go team, building APIs with Postgres and Docker",
			want: "Golang, API, PostgreSQL, Docker",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := m.Map(context.Background(), tt.text)
			if err != nil {
				t.Fatalf("Map() error = %v", err)
			}
			if got := names(t, g, p); got != tt.want {
				t.Errorf("Map(%q) found %q, want %q", tt.text, got, tt.want)
			}
			if p.Source != SourceMatcher {
				t.Errorf("Source = %q, want %q", p.Source, SourceMatcher)
			}
			for _, r := range p.Requirements {
				if r.Target != profile.Working {
					t.Errorf("skill %d has target %v, want working", r.Skill, r.Target)
				}
			}
		})
	}
}

func TestMatcherKindAndLabel(t *testing.T) {
	m, err := NewMatcher(kitGraph(t))
	if err != nil {
		t.Fatalf("NewMatcher() error = %v", err)
	}
	long := strings.Repeat("learn Docker and then ", 10)

	tests := []struct {
		name      string
		text      string
		wantLabel string // empty: only the general checks apply
	}{
		{name: "short text is the label", text: "  Move to Docker  ", wantLabel: "Move to Docker"},
		{name: "inner space is tidied", text: "Move   to\n Docker", wantLabel: "Move to Docker"},
		{name: "long text is shortened", text: long},
		{name: "long text without spaces is shortened", text: "Docker " + strings.Repeat("é", 200)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := m.Map(context.Background(), tt.text)
			if err != nil {
				t.Fatalf("Map() error = %v", err)
			}
			if p.Kind != plan.Stack {
				t.Errorf("Kind = %q, want stack", p.Kind)
			}
			if tt.wantLabel != "" && p.Label != tt.wantLabel {
				t.Errorf("Label = %q, want %q", p.Label, tt.wantLabel)
			}
			if p.Label == "" || len(p.Label) > plan.MaxLabelLen || !utf8.ValidString(p.Label) {
				t.Errorf("Label = %q (%d bytes): want a valid, non-empty label of at most %d bytes", p.Label, len(p.Label), plan.MaxLabelLen)
			}
		})
	}
}

func TestMatcherStopsWhenContextIsDone(t *testing.T) {
	m, err := NewMatcher(kitGraph(t))
	if err != nil {
		t.Fatalf("NewMatcher() error = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := m.Map(ctx, "Docker"); err == nil {
		t.Error("Map() error = nil with a cancelled context")
	}
}

func TestNewMatcherRejectsAnAliasForAnUnknownSkill(t *testing.T) {
	g, err := skill.Parse(strings.NewReader(`[{"id": 1, "name": "Git", "parent_id": null}]`))
	if err != nil {
		t.Fatal(err)
	}
	// The built-in aliases name skills this one-skill graph does not have.
	if _, err := NewMatcher(g); err == nil || !strings.Contains(err.Error(), "alias") {
		t.Errorf("NewMatcher() error = %v, want one about an alias", err)
	}
}
