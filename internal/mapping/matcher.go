package mapping

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/plan"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/profile"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
)

// alias is another way people write a skill's name.
type alias struct {
	text  string
	skill string // the skill's name in the graph
	// exact makes the match case-sensitive. "Go" needs it: "go" is a verb.
	exact bool
}

// aliases is written by hand. NewMatcher checks every skill name in it
// against the graph.
var aliases = []alias{
	{text: "Go", skill: "Golang", exact: true},
	{text: "Postgres", skill: "PostgreSQL"},
	{text: "JS", skill: "JavaScript"},
	{text: "TS", skill: "TypeScript"},
	{text: "Node", skill: "Node.js"},
	{text: "NodeJS", skill: "Node.js"},
	{text: "React", skill: "React.js"},
	{text: "ReactJS", skill: "React.js"},
	{text: "Vue", skill: "Vue.js"},
	{text: "NextJS", skill: "Next.js"},
	{text: "Express", skill: "Express.js"},
	{text: "NestJS", skill: "Nest.js"},
	{text: "k8s", skill: "Kubernetes"},
	{text: "GCP", skill: "Google Cloud"},
	{text: "Mongo", skill: "MongoDB"},
	{text: "dotnet", skill: ".NET"},
	{text: "C sharp", skill: "C#"},
	{text: "SQL Server", skill: "MSSQL"},
	{text: "Spring", skill: "Spring Boot"},
	{text: "REST", skill: "REST API", exact: true},
	{text: "RESTful", skill: "REST API"},
	{text: "ML", skill: "Machine Learning"},
	{text: "Power BI", skill: "Microsoft Power BI"},
	{text: "S3", skill: "AWS S3"},
	{text: "Lambda", skill: "AWS Lambda"},
	{text: "Tailwind CSS", skill: "Tailwind"},
}

// term is one piece of text the matcher looks for.
type term struct {
	text  string // lower-cased unless exact
	skill skill.ID
	exact bool
}

// Matcher finds skills in free text by their names and aliases. It needs
// no network and never fails on its own, which makes it the fallback for
// the LLM.
type Matcher struct {
	terms []term
}

// NewMatcher builds a matcher for the skills of graph.
func NewMatcher(graph *skill.Graph) (*Matcher, error) {
	var terms []term
	for _, s := range graph.All() {
		terms = append(terms, term{text: strings.ToLower(s.Name), skill: s.ID})
	}
	for _, a := range aliases {
		s, ok := graph.ByName(a.skill)
		if !ok {
			return nil, fmt.Errorf("alias %q names skill %q, which is not in the skill graph", a.text, a.skill)
		}
		text := a.text
		if !a.exact {
			text = strings.ToLower(text)
		}
		terms = append(terms, term{text: text, skill: s.ID, exact: a.exact})
	}
	return &Matcher{terms: terms}, nil
}

// span is one place in the text where a term was found.
type span struct {
	start, end int
	skill      skill.ID
}

// Map proposes every skill whose name or alias appears in text as a whole
// word, at level working, in the order they appear. Text without any
// skill gives a proposal without requirements, not an error.
func (m *Matcher) Map(ctx context.Context, text string) (Proposal, error) {
	if err := ctx.Err(); err != nil {
		return Proposal{}, fmt.Errorf("matching skills: %w", err)
	}

	// Lower-casing byte by byte keeps every position the same as in text,
	// which strings.ToLower does not promise for all letters.
	lower := asciiLower(text)
	var found []span
	for _, t := range m.terms {
		haystack := lower
		if t.exact {
			haystack = text
		}
		for from := 0; ; {
			i := strings.Index(haystack[from:], t.text)
			if i < 0 {
				break
			}
			start := from + i
			if end, ok := wholeWord(haystack, start, start+len(t.text)); ok {
				found = append(found, span{start: start, end: end, skill: t.skill})
			}
			from = start + 1
		}
	}

	// The longest match wins where two overlap: "REST API" beats "API".
	slices.SortFunc(found, func(a, b span) int {
		return cmp.Or(
			cmp.Compare(b.end-b.start, a.end-a.start),
			cmp.Compare(a.start, b.start),
		)
	})
	var kept []span
	for _, f := range found {
		overlaps := slices.ContainsFunc(kept, func(k span) bool { return f.start < k.end && k.start < f.end })
		if !overlaps {
			kept = append(kept, f)
		}
	}
	slices.SortFunc(kept, func(a, b span) int { return cmp.Compare(a.start, b.start) })

	p := Proposal{Kind: plan.Stack, Label: label(text), Source: SourceMatcher}
	seen := make(map[skill.ID]bool)
	for _, k := range kept {
		if seen[k.skill] {
			continue
		}
		seen[k.skill] = true
		p.Requirements = append(p.Requirements, plan.Requirement{Skill: k.skill, Target: profile.Working})
	}
	return p, nil
}

// asciiLower lower-cases the ASCII letters of s and leaves every other
// byte alone, so that positions in the result are positions in s.
func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}

// wholeWord reports whether s[start:end] stands on its own: no letter or
// digit right before it, and none right after. A single plural "s" after
// it is accepted; the end returned is then one past it.
func wholeWord(s string, start, end int) (int, bool) {
	if r, _ := utf8.DecodeLastRuneInString(s[:start]); isWordRune(r) {
		return end, false
	}
	rest := s[end:]
	if strings.HasPrefix(rest, "s") || strings.HasPrefix(rest, "S") {
		if r, _ := utf8.DecodeRuneInString(rest[1:]); !isWordRune(r) {
			return end + 1, true
		}
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return end, !isWordRune(r)
}

// isWordRune reports whether r can be part of a word. The rune that
// DecodeRune returns for an empty string is not one.
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// label shortens goal text to a label: tidy spacing, at most
// plan.MaxLabelLen bytes, cut at a word where possible.
func label(text string) string {
	l := strings.Join(strings.Fields(text), " ")
	if len(l) <= plan.MaxLabelLen {
		if l == "" {
			return "My goal"
		}
		return l
	}
	const ellipsis = "…"
	cut := plan.MaxLabelLen - len(ellipsis)
	// Step back to the start of a character, so none is cut in half.
	for cut > 0 && !utf8.RuneStart(l[cut]) {
		cut--
	}
	if space := strings.LastIndexByte(l[:cut], ' '); space > cut/2 {
		cut = space
	}
	return strings.TrimRight(l[:cut], " ,.;:") + ellipsis
}
