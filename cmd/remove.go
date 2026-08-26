package cmd

import (
	"fmt"

	"github.com/samsa0201/ccp/internal/config"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:     "rm <name>",
	Aliases: []string{"remove"},
	Short:   "Remove a profile",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		cfg, err := config.Load()
		if err != nil {
			return err
		}

		if !cfg.HasProfile(name) {
			return fmt.Errorf("profile %q not found", name)
		}

		return removeProfile(cfg, name)
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
}
