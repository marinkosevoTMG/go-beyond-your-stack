package profile

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
)

func TestEveryLevelHasANameAndParsesBack(t *testing.T) {
	// If a level is added after Advanced without a name, this fails.
	if got, want := len(levelNames), int(Advanced)+1; got != want {
		t.Fatalf("levelNames has %d entries, want %d: a level was added without a name", got, want)
	}
	for l := None; l <= Advanced; l++ {
		name := l.String()
		if name == "" || strings.HasPrefix(name, "Level(") {
			t.Errorf("level %d has no name", int(l))
			continue
		}
		back, err := ParseLevel(name)
		if err != nil || back != l {
			t.Errorf("ParseLevel(%q) = %v, %v; want %v", name, back, err, l)
		}
	}
}

func TestLevelsAreOrdered(t *testing.T) {
	if !(None < Basic && Basic < Working && Working < Advanced) {
		t.Error("levels are not in the order none, basic, working, advanced")
	}
}

func TestParseLevelRejectsUnknownNames(t *testing.T) {
	for _, name := range []string{"", "expert", "BASIC ", "3"} {
		if _, err := ParseLevel(name); err == nil {
			t.Errorf("ParseLevel(%q) error = nil, want an error", name)
		}
	}
}

func TestLevelIsStoredByName(t *testing.T) {
	data, err := json.Marshal(Held{Skill: 1, Level: Working, Years: 3})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"skill":1,"level":"working","years":3}`; string(data) != want {
		t.Errorf("JSON = %s, want %s", data, want)
	}
	var back Held
	if err := json.Unmarshal(data, &back); err != nil || back.Level != Working {
		t.Errorf("decoding gave %+v, %v", back, err)
	}
	if err := json.Unmarshal([]byte(`{"skill":1,"level":"guru","years":3}`), &back); err == nil {
		t.Error("decoding an unknown level gave no error")
	}
}

func TestProfileSet(t *testing.T) {
	const php, git skill.ID = 1, 233
	start := Profile{Held: []Held{{Skill: php, Level: Basic, Years: 1}}}

	tests := []struct {
		name      string
		held      Held
		wantErr   string
		wantLevel Level // of held.Skill afterwards
		wantLen   int
	}{
		{name: "add a skill", held: Held{Skill: git, Level: Working, Years: 2}, wantLevel: Working, wantLen: 2},
		{name: "replace a held skill", held: Held{Skill: php, Level: Advanced, Years: 6}, wantLevel: Advanced, wantLen: 1},
		{name: "zero years is allowed", held: Held{Skill: git, Level: Basic, Years: 0}, wantLevel: Basic, wantLen: 2},
		{name: "level none cannot be held", held: Held{Skill: git, Level: None}, wantErr: "level", wantLevel: None, wantLen: 1},
		{name: "level out of range", held: Held{Skill: git, Level: Advanced + 1}, wantErr: "level", wantLevel: None, wantLen: 1},
		{name: "negative years", held: Held{Skill: git, Level: Basic, Years: -1}, wantErr: "years", wantLevel: None, wantLen: 1},
		{name: "too many years", held: Held{Skill: git, Level: Basic, Years: MaxYears + 1}, wantErr: "years", wantLevel: None, wantLen: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Profile{Held: append([]Held(nil), start.Held...)}
			err := p.Set(tt.held)
			if tt.wantErr == "" && err != nil {
				t.Fatalf("Set() error = %v", err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Fatalf("Set() error = %v, want one containing %q", err, tt.wantErr)
			}
			if got := p.Level(tt.held.Skill); got != tt.wantLevel {
				t.Errorf("Level() = %v, want %v", got, tt.wantLevel)
			}
			if len(p.Held) != tt.wantLen {
				t.Errorf("profile holds %d skills, want %d", len(p.Held), tt.wantLen)
			}
		})
	}
}

func TestProfileRemove(t *testing.T) {
	p := Profile{Held: []Held{{Skill: 1, Level: Basic}, {Skill: 2, Level: Working}}}
	if !p.Remove(1) {
		t.Error("Remove(1) = false for a held skill")
	}
	if p.Remove(1) {
		t.Error("Remove(1) = true for a skill that is no longer held")
	}
	if p.Level(1) != None || p.Level(2) != Working {
		t.Errorf("after Remove: levels are %v and %v, want none and working", p.Level(1), p.Level(2))
	}
}
