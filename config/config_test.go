package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRuleValidate(t *testing.T) {
	tests := []struct {
		name    string
		rule    Rule
		wantErr bool
	}{
		{"from_shell only", Rule{FromShell: "$HOME", To: "~"}, false},
		{"from_regex only", Rule{FromRegex: "^/tmp", To: "/t"}, false},
		{"both", Rule{FromShell: "foo", FromRegex: "bar", To: "baz"}, true},
		{"neither", Rule{To: "baz"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.rule.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConfigValidate(t *testing.T) {
	cfg := Config{
		Abbreviations: []Rule{
			{FromShell: "$HOME", To: "~"},
			{To: "bad"},
		},
	}
	if err := cfg.Validate(); err == nil {
		t.Error("expected validation error for rule with neither from_shell nor from_regex")
	}
}

func TestLoadAndParse(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	content := `abbreviations:
  - from_shell: "$HOME"
    to: "~"
  - from_regex: "^/tmp/"
    to: "/t/"
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if len(cfg.Abbreviations) != 2 {
		t.Fatalf("expected 2 rules, got %d", len(cfg.Abbreviations))
	}
	if cfg.Abbreviations[0].FromShell != "$HOME" {
		t.Errorf("expected from_shell=$HOME, got %q", cfg.Abbreviations[0].FromShell)
	}
	if cfg.Abbreviations[1].FromRegex != "^/tmp/" {
		t.Errorf("expected from_regex=^/tmp/, got %q", cfg.Abbreviations[1].FromRegex)
	}
}

func TestEnsureConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tsuimux", "config.yaml")

	if err := EnsureConfig(path); err != nil {
		t.Fatalf("EnsureConfig() error: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() after EnsureConfig error: %v", err)
	}
	if len(cfg.Abbreviations) != 1 {
		t.Fatalf("expected 1 default rule, got %d", len(cfg.Abbreviations))
	}
	if cfg.Abbreviations[0].FromShell != "$HOME" {
		t.Errorf("expected default rule from_shell=$HOME, got %q", cfg.Abbreviations[0].FromShell)
	}

	// calling again should not error (file exists)
	if err := EnsureConfig(path); err != nil {
		t.Fatalf("second EnsureConfig() error: %v", err)
	}
}

func TestLoadEmptyAbbreviations(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	content := "abbreviations: []\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if len(cfg.Abbreviations) != 0 {
		t.Fatalf("expected 0 rules, got %d", len(cfg.Abbreviations))
	}
}

func TestLoadNoAbbreviationsKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	content := "# empty config\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.Abbreviations != nil {
		t.Fatalf("expected nil abbreviations, got %v", cfg.Abbreviations)
	}
}
