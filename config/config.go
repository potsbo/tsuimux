package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Rule struct {
	FromShell string `yaml:"from_shell,omitempty"`
	FromRegex string `yaml:"from_regex,omitempty"`
	To        string `yaml:"to"`
}

type Config struct {
	Abbreviations []Rule `yaml:"abbreviations"`
}

func (r Rule) Validate() error {
	hasShell := r.FromShell != ""
	hasRegex := r.FromRegex != ""
	if hasShell && hasRegex {
		return fmt.Errorf("rule has both from_shell and from_regex: from_shell=%q from_regex=%q", r.FromShell, r.FromRegex)
	}
	if !hasShell && !hasRegex {
		return fmt.Errorf("rule has neither from_shell nor from_regex")
	}
	return nil
}

func (c Config) Validate() error {
	for i, r := range c.Abbreviations {
		if err := r.Validate(); err != nil {
			return fmt.Errorf("abbreviations[%d]: %w", i, err)
		}
	}
	return nil
}

func DefaultConfig() Config {
	return Config{
		Abbreviations: []Rule{
			{FromShell: "$HOME", To: "~"},
		},
	}
}

func DefaultConfigPath() string {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "tsuimux", "config.yaml")
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validating config: %w", err)
	}
	return &cfg, nil
}

func EnsureConfig(path string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	cfg := DefaultConfig()
	data, err := yaml.Marshal(&cfg)
	if err != nil {
		return fmt.Errorf("marshaling default config: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}
	header := "# tsuimux configuration\n# abbreviation rules (applied top to bottom)\n# string values are evaluated as POSIX shell ($VAR, $(command))\n"
	if err := os.WriteFile(path, []byte(header+string(data)), 0o644); err != nil {
		return fmt.Errorf("writing default config: %w", err)
	}
	return nil
}
