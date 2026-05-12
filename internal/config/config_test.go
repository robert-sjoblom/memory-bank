package config

import (
	"path/filepath"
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
