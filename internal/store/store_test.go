package store

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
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
