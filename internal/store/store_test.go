package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/plan"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/profile"
	"github.com/marinkosevoTMG/go-beyond-your-stack/internal/skill"
)

func labels(users []User) []string {
	out := make([]string, 0, len(users))
	for _, u := range users {
		out = append(out, u.Label)
	}
	return out
}

func TestOpenSeedsDemoUsersOnFirstStart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "data.json")

	s, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	users, err := s.Users(ctx)
	if err != nil {
		t.Fatalf("Users() error = %v", err)
	}
	want := []string{"New user", "PHP developer", "Junior frontend developer"}
	if got := labels(users); !slices.Equal(got, want) {
		t.Errorf("labels = %q, want %q", got, want)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("data file was not written: %v", err)
	}
}

func TestOpenReusesExistingFile(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "data.json")
	content := `{"version": 1, "users": [{"id": "only", "label": "Only user"}]}`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	s, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	users, err := s.Users(ctx)
	if err != nil {
		t.Fatalf("Users() error = %v", err)
	}
	if got, want := labels(users), []string{"Only user"}; !slices.Equal(got, want) {
		t.Errorf("labels = %q, want %q", got, want)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != content {
		t.Errorf("Open() rewrote an existing file")
	}
}

func TestOpenLeavesNoTemporaryFiles(t *testing.T) {
	dir := t.TempDir()
	if _, err := Open(context.Background(), filepath.Join(dir, "data.json")); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "data.json" {
		t.Errorf("directory holds %d entries, want only data.json", len(entries))
	}
}

func TestOpenErrors(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{name: "not JSON", content: "{", wantErr: "decoding"},
		{name: "newer format", content: `{"version": 99, "users": []}`, wantErr: "format version 99"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "data.json")
			if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := Open(context.Background(), path)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Open() error = %v, want one containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestOpenStopsWhenContextIsDone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Open(ctx, filepath.Join(t.TempDir(), "data.json")); err == nil {
		t.Fatal("Open() error = nil with a cancelled context")
	}
}

func TestUsersReturnsACopy(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "data.json"))
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	first, _ := s.Users(ctx)
	first[0].Label = "changed by the caller"
	second, _ := s.Users(ctx)
	if second[0].Label == "changed by the caller" {
		t.Error("Users() exposed the store's own slice")
	}
}

func TestUser(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "data.json"))
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}

	u, err := s.User(ctx, "php-developer")
	if err != nil {
		t.Fatalf("User() error = %v", err)
	}
	if u.Label != "PHP developer" || len(u.Profile.Held) == 0 {
		t.Errorf("User() = %+v, want the PHP developer with a seeded profile", u)
	}

	if _, err := s.User(ctx, "nobody"); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("User(nobody) error = %v, want ErrUserNotFound", err)
	}
}

func TestUpdateUserIsSavedAndSurvivesReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "data.json")
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}

	err = s.UpdateUser(ctx, "new-user", func(u *User) error {
		return u.Profile.Set(profile.Held{Skill: 233, Level: profile.Working, Years: 2})
	})
	if err != nil {
		t.Fatalf("UpdateUser() error = %v", err)
	}

	reopened, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("second Open() error = %v", err)
	}
	u, err := reopened.User(ctx, "new-user")
	if err != nil {
		t.Fatalf("User() error = %v", err)
	}
	if got := u.Profile.Level(233); got != profile.Working {
		t.Errorf("level after reopen = %v, want working", got)
	}
}

func TestUpdateUserKeepsTheOldStateWhenTheChangeFails(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "data.json"))
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	refused := errors.New("refused")

	err = s.UpdateUser(ctx, "new-user", func(u *User) error {
		u.Label = "half a change"
		u.Profile.Held = append(u.Profile.Held, profile.Held{Skill: 1, Level: profile.Basic})
		return refused
	})
	if !errors.Is(err, refused) {
		t.Fatalf("UpdateUser() error = %v, want the change's own error", err)
	}

	u, _ := s.User(ctx, "new-user")
	if u.Label != "New user" || len(u.Profile.Held) != 0 {
		t.Errorf("a failed change was kept: %+v", u)
	}
}

func TestUpdateUserUnknownUser(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "data.json"))
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	err = s.UpdateUser(ctx, "nobody", func(*User) error { return nil })
	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("UpdateUser(nobody) error = %v, want ErrUserNotFound", err)
	}
}

func TestGoalIsSavedAndCopied(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "data.json")
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	goal := plan.Goal{Kind: plan.Stack, Label: "Move to Go", Requirements: []plan.Requirement{
		{Skill: 233, Target: profile.Working},
	}}
	err = s.UpdateUser(ctx, "new-user", func(u *User) error {
		u.Goal = &goal
		return nil
	})
	if err != nil {
		t.Fatalf("UpdateUser() error = %v", err)
	}

	reopened, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("second Open() error = %v", err)
	}
	u, _ := reopened.User(ctx, "new-user")
	if u.Goal == nil || u.Goal.Label != "Move to Go" || len(u.Goal.Requirements) != 1 {
		t.Fatalf("goal after reopen = %+v", u.Goal)
	}

	u.Goal.Requirements[0].Target = profile.Advanced
	again, _ := reopened.User(ctx, "new-user")
	if again.Goal.Requirements[0].Target != profile.Working {
		t.Error("User() exposed the store's own goal")
	}
}

func TestUserReturnsACopy(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "data.json"))
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	u, _ := s.User(ctx, "php-developer")
	u.Profile.Held[0].Level = profile.None
	again, _ := s.User(ctx, "php-developer")
	if again.Profile.Held[0].Level == profile.None {
		t.Error("User() exposed the store's own profile")
	}
}

func TestUpdateUserIsSafeForConcurrentUse(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "data.json"))
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}

	const writers = 8
	var wg sync.WaitGroup
	for i := range writers {
		wg.Go(func() {
			err := s.UpdateUser(ctx, "new-user", func(u *User) error {
				return u.Profile.Set(profile.Held{Skill: skill.ID(i + 1), Level: profile.Basic})
			})
			if err != nil {
				t.Errorf("UpdateUser() error = %v", err)
			}
			if _, err := s.Users(ctx); err != nil {
				t.Errorf("Users() error = %v", err)
			}
		})
	}
	wg.Wait()

	u, err := s.User(ctx, "new-user")
	if err != nil {
		t.Fatalf("User() error = %v", err)
	}
	if got := len(u.Profile.Held); got != writers {
		t.Errorf("%d held skills, want %d: an update was lost", got, writers)
	}
}
