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
