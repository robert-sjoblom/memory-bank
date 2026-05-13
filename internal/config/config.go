package config

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Database Database `yaml:"database"`
	Identity Identity `yaml:"identity"`
}

type Database struct {
	URL string `yaml:"url"`
}

type Identity struct {
	UserID string `yaml:"user_id"`
	Token  string `yaml:"token"`
}

func Parse(r io.Reader) (*Config, error) {
	var c Config
	if err := yaml.NewDecoder(r).Decode(&c); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return &c, nil
}

func Load() (*Config, error) {
	path, err := Path()
	if err != nil {
		return nil, fmt.Errorf("get config path: %w", err)
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open config %s: %w", path, err)
	}
	defer f.Close()

	return Parse(f)
}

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
