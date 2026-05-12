package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// Path resolves the config file location in priority order:
//  1. MEMORY_BANK_CONFIG env var (absolute path)
//  2. $XDG_CONFIG_HOME/memory-bank/config.yml
//  3. $HOME/.config/memory-bank/config.yml
func Path() (string, error) {
	if p := os.Getenv("MEMORY_BANK_CONFIG"); p != "" {
		return p, nil
	}

	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("home dir: %w", err)
		}
		base = filepath.Join(home, ".config")
	}

	return filepath.Join(base, "memory-bank", "config.yml"), nil
}
