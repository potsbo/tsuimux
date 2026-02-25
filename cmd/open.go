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

		// Check if a session already exists for this directory
		existing, err := tmux.FindSessionByPath(dir)
		if err != nil {
			return err
		}
		if existing != nil {
			return attachOrSwitch(existing.Name)
		}

		// Generate session name
		name, err := abbreviate.Abbreviate(dir, cfg.Abbreviations, ignoreConfigErrors)
		if err != nil {
			return err
		}

		// Avoid name collision
		name, err = uniqueName(name)
		if err != nil {
			return err
		}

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

func uniqueName(name string) (string, error) {
	exists, err := tmux.SessionNameExists(name)
	if err != nil {
		return "", err
	}
	if !exists {
		return name, nil
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s-%d", name, i)
		exists, err := tmux.SessionNameExists(candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}
}
