package skill

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantLen int
		wantErr string // substring of the error; empty means no error
	}{
		{
			name: "roots and children",
			input: `[
				{"id": 1, "name": "SQL", "parent_id": null},
				{"id": 2, "name": "PostgreSQL", "parent_id": 1},
				{"id": 3, "name": "Git", "parent_id": null}
			]`,
			wantLen: 3,
		},
		{
			name: "child listed before its parent",
			input: `[
				{"id": 2, "name": "PostgreSQL", "parent_id": 1},
				{"id": 1, "name": "SQL", "parent_id": null}
			]`,
			wantLen: 2,
		},
		{
			name:    "empty list",
			input:   `[]`,
			wantErr: "no skills",
		},
		{
			name:    "not JSON",
			input:   `skills`,
			wantErr: "decoding skills",
		},
		{
			name: "duplicate ID",
			input: `[
				{"id": 1, "name": "SQL", "parent_id": null},
				{"id": 1, "name": "Git", "parent_id": null}
			]`,
			wantErr: `skill 1 "Git": duplicate ID`,
		},
		{
			name: "duplicate name, whatever the case",
			input: `[
				{"id": 1, "name": "SQL", "parent_id": null},
				{"id": 2, "name": "sql", "parent_id": null}
			]`,
			wantErr: `skill 2 "sql": duplicate name`,
		},
		{
			name:    "empty name",
			input:   `[{"id": 7, "name": " ", "parent_id": null}]`,
			wantErr: "skill 7: empty name",
		},
		{
			name:    "missing parent",
			input:   `[{"id": 2, "name": "PostgreSQL", "parent_id": 9}]`,
			wantErr: `skill 2 "PostgreSQL": parent 9 not found`,
		},
		{
			name:    "own parent",
			input:   `[{"id": 2, "name": "PostgreSQL", "parent_id": 2}]`,
			wantErr: `skill 2 "PostgreSQL": parent chain forms a cycle`,
		},
		{
			name: "cycle of two",
			input: `[
				{"id": 1, "name": "SQL", "parent_id": 2},
				{"id": 2, "name": "PostgreSQL", "parent_id": 1}
			]`,
			wantErr: "parent chain forms a cycle",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, err := Parse(strings.NewReader(tt.input))
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("Parse() error = nil, want one containing %q", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Parse() error = %q, want one containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if got := g.Len(); got != tt.wantLen {
				t.Errorf("Len() = %d, want %d", got, tt.wantLen)
			}
		})
	}
}

func testGraph(t *testing.T) *Graph {
	t.Helper()
	g, err := Parse(strings.NewReader(`[
		{"id": 92, "name": "SQL", "parent_id": null},
		{"id": 14, "name": "PostgreSQL", "parent_id": 92},
		{"id": 233, "name": "Git", "parent_id": null}
	]`))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	return g
}

func TestLookup(t *testing.T) {
	g := testGraph(t)
	if s, ok := g.Lookup(14); !ok || s.Name != "PostgreSQL" {
		t.Errorf("Lookup(14) = %+v, %t; want PostgreSQL", s, ok)
	}
	if _, ok := g.Lookup(999); ok {
		t.Error("Lookup(999) found a skill that is not in the graph")
	}
}

func TestByName(t *testing.T) {
	g := testGraph(t)
	tests := []struct {
		name   string
		wantID ID
		wantOK bool
	}{
		{name: "PostgreSQL", wantID: 14, wantOK: true},
		{name: "  postgresql ", wantID: 14, wantOK: true},
		{name: "Postgres", wantOK: false},
		{name: "", wantOK: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, ok := g.ByName(tt.name)
			if ok != tt.wantOK || s.ID != tt.wantID {
				t.Errorf("ByName(%q) = %d, %t; want %d, %t", tt.name, s.ID, ok, tt.wantID, tt.wantOK)
			}
		})
	}
}

func TestAllIsSortedByName(t *testing.T) {
	var names []string
	for _, s := range testGraph(t).All() {
		names = append(names, s.Name)
	}
	if got, want := strings.Join(names, ","), "Git,PostgreSQL,SQL"; got != want {
		t.Errorf("All() names = %s, want %s", got, want)
	}
}

func TestDepthAndParent(t *testing.T) {
	g := testGraph(t)
	tests := []struct {
		id         ID
		wantDepth  int
		wantParent ID // 0 means no parent
	}{
		{id: 92, wantDepth: 0},
		{id: 14, wantDepth: 1, wantParent: 92},
		{id: 233, wantDepth: 0},
	}
	for _, tt := range tests {
		if got := g.Depth(tt.id); got != tt.wantDepth {
			t.Errorf("Depth(%d) = %d, want %d", tt.id, got, tt.wantDepth)
		}
		parent, ok := g.Parent(tt.id)
		if ok != (tt.wantParent != 0) || parent.ID != tt.wantParent {
			t.Errorf("Parent(%d) = %d, %t; want %d", tt.id, parent.ID, ok, tt.wantParent)
		}
	}
}
