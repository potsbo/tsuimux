package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/potsbo/tsuimux/abbreviate"
	"github.com/potsbo/tsuimux/config"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(abbreviateCmd)
}

var abbreviateCmd = &cobra.Command{
	Use:   "abbreviate <path>",
	Short: "Show the session name that would be generated for a path",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := filepath.Abs(args[0])
		if err != nil {
			return fmt.Errorf("resolving path: %w", err)
		}

		cfgPath := config.DefaultConfigPath()
		if err := config.EnsureConfig(cfgPath); err != nil {
			return err
		}

		cfg, err := config.Load(cfgPath)
		if err != nil {
			return err
		}

		name, err := abbreviate.Abbreviate(path, cfg.Abbreviations, false)
		if err != nil {
			return err
		}

		fmt.Println(name)
		return nil
	},
}
