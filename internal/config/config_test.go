package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPath(t *testing.T) {
	t.Run("MEMORY_BANK_CONFIG wins", func(t *testing.T) {
		t.Setenv("MEMORY_BANK_CONFIG", "/tmp/explicit.yml")
		t.Setenv("XDG_CONFIG_HOME", "/should-not-use")
		t.Setenv("HOME", "/should-not-use")

		got, err := Path()
		if err != nil {
			t.Fatalf("Path() error = %v", err)
		}
		if got != "/tmp/explicit.yml" {
			t.Errorf("got %q, want %q", got, "/tmp/explicit.yml")
		}
	})

	t.Run("XDG_CONFIG_HOME when MEMORY_BANK_CONFIG empty", func(t *testing.T) {
		t.Setenv("MEMORY_BANK_CONFIG", "")
		t.Setenv("XDG_CONFIG_HOME", "/xdg")
		t.Setenv("HOME", "/should-not-use")

		got, err := Path()
		if err != nil {
			t.Fatalf("Path() error = %v", err)
		}
		want := filepath.Join("/xdg", "memory-bank", "config.yml")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("HOME/.config fallback", func(t *testing.T) {
		t.Setenv("MEMORY_BANK_CONFIG", "")
		t.Setenv("XDG_CONFIG_HOME", "")
		t.Setenv("HOME", "/home/test")

		got, err := Path()
		if err != nil {
			t.Fatalf("Path() error = %v", err)
		}
		want := filepath.Join("/home/test", ".config", "memory-bank", "config.yml")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("error when HOME unavailable", func(t *testing.T) {
		t.Setenv("MEMORY_BANK_CONFIG", "")
		t.Setenv("XDG_CONFIG_HOME", "")
		t.Setenv("HOME", "")

		if _, err := Path(); err == nil {
			t.Error("expected error when HOME is empty, got nil")
		}
	})
}

func TestParse(t *testing.T) {
	input := `
database:
  url: postgres://example
identity:
  user_id: abc
  token: sk_mb_xyz
`

	c, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("parsing config input failed: %s", err)
	}

	wantedDbUrl := "postgres://example"
	if c.Database.URL != wantedDbUrl {
		t.Errorf("config database url: %q, wanted %q", c.Database.URL, wantedDbUrl)
	}

	wantedUserId := "abc"
	if c.Identity.UserID != wantedUserId {
		t.Errorf("config user id: %q, wanted %q", c.Identity.UserID, wantedUserId)
	}

	wantedToken := "sk_mb_xyz"
	if c.Identity.Token != wantedToken {
		t.Errorf("config token: %q, wanted %q", c.Identity.Token, wantedToken)
	}
}
