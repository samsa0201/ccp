package cmd

import (
	"github.com/samsa0201/ccp/internal/config"
	"github.com/spf13/cobra"
)

var editCmd = &cobra.Command{
	Use:   "edit <name>",
	Short: "Edit a profile in $EDITOR",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		cfg, err := config.Load()
		if err != nil {
			return err
		}

		return editProfile(cfg, name)
	},
}

func init() {
	rootCmd.AddCommand(editCmd)
}
