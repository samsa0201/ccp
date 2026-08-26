package cmd

import (
	"github.com/samsa0201/ccp/internal/config"
	"github.com/samsa0201/ccp/internal/tui"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <name>",
	Short: "Add a new profile (interactive TUI form)",
	Args:  cobra.ExactArgs(1),
	RunE:  runAdd,
}

func init() {
	rootCmd.AddCommand(addCmd)
}

// runAdd opens the TUI add form with the given name pre-filled.
func runAdd(cmd *cobra.Command, args []string) error {
	if err := config.EnsureDefault(); err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	result, err := tui.RunWithName(cfg, args[0])
	if err != nil {
		return err
	}
	if result.Action != tui.ActionAdd || result.Profile == "" {
		return nil
	}
	return saveNewProfile(cfg, result.Profile, result.AddProfile)
}
