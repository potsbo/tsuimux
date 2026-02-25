package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/potsbo/tsuimux/abbreviate"
	"github.com/potsbo/tsuimux/config"
	"github.com/potsbo/tsuimux/tmux"
	"github.com/spf13/cobra"
)

var ignoreConfigErrors bool

func init() {
	openCmd.Flags().BoolVar(&ignoreConfigErrors, "ignore-config-errors", false, "skip rules with errors instead of aborting")
	rootCmd.AddCommand(openCmd)
}

var openCmd = &cobra.Command{
	Use:   "open [directory]",
	Short: "Open a tmux session for a directory",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, err := resolveDir(args)
		if err != nil {
			return err
		}

		cfgPath := config.DefaultConfigPath()
		if err := config.EnsureConfig(cfgPath); err != nil {
			return err
		}

		cfg, err := config.Load(cfgPath)
		if err != nil {
			if !ignoreConfigErrors {
				return err
			}
			cfg = &config.Config{}
		}

		// List existing sessions once
		sessions, err := tmux.ListSessions()
		if err != nil {
			return err
		}

		// Check if a session already exists for this directory
		for _, s := range sessions {
			if s.Path == dir {
				return attachOrSwitch(s.Name)
			}
		}

		// Generate session name
		name, err := abbreviate.Abbreviate(dir, cfg.Abbreviations, ignoreConfigErrors)
		if err != nil {
			return err
		}

		// Make valid tmux session name
		name = sanitizeSessionName(name)
		name = uniqueName(name, sessions)

		// Create and attach
		if err := tmux.NewSession(name, dir); err != nil {
			return err
		}
		return attachOrSwitch(name)
	},
}

func resolveDir(args []string) (string, error) {
	var dir string
	if len(args) > 0 {
		dir = args[0]
	} else {
		d, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("getting current directory: %w", err)
		}
		dir = d
	}

	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("resolving path: %w", err)
	}
	abs = strings.TrimRight(abs, "/")

	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("directory does not exist: %s", abs)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("not a directory: %s", abs)
	}

	return abs, nil
}

func attachOrSwitch(name string) error {
	if tmux.IsInsideTmux() {
		return tmux.SwitchClient(name)
	}
	return tmux.AttachSession(name)
}

func sanitizeSessionName(s string) string {
	s = strings.ReplaceAll(s, ".", "_")
	s = strings.ReplaceAll(s, ":", "_")
	return s
}

func uniqueName(name string, sessions []tmux.Session) string {
	taken := make(map[string]bool, len(sessions))
	for _, s := range sessions {
		taken[s.Name] = true
	}
	if !taken[name] {
		return name
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s-%d", name, i)
		if !taken[candidate] {
			return candidate
		}
	}
}
