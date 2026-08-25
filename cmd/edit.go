package cmd

import (
	"fmt"
	"os"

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

		if !cfg.HasProfile(name) {
			return fmt.Errorf("profile %q not found", name)
		}

		p := cfg.Profiles[name]
		tmpFile, err := config.WriteProfileToTemp(name, p)
		if err != nil {
			return fmt.Errorf("creating temp file: %w", err)
		}
		defer os.Remove(tmpFile)

		if err := config.OpenInEditor(tmpFile); err != nil {
			return fmt.Errorf("editor: %w", err)
		}

		editedName, editedProfile, err := config.ReadProfileFromFile(tmpFile)
		if err != nil {
			return fmt.Errorf("reading edited profile: %w", err)
		}

		if err := config.ValidateProfileName(editedName); err != nil {
			return err
		}

		delete(cfg.Profiles, name)
		cfg.Profiles[editedName] = editedProfile

		if err := config.Save(cfg); err != nil {
			return err
		}

		fmt.Fprintf(os.Stderr, "Profile %q updated.\n", editedName)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(editCmd)
}

func runEditInteractive(cfg *config.Config) error {
	names := config.ProfileNames(cfg)
	if len(names) == 0 {
		return fmt.Errorf("no profiles to edit")
	}
	fmt.Fprintln(os.Stderr, "Select profile to edit:")
	for i, name := range names {
		fmt.Fprintf(os.Stderr, "  %d. %s\n", i+1, name)
	}
	fmt.Fprint(os.Stderr, "Choice: ")
	var choice int
	if _, err := fmt.Scan(&choice); err != nil || choice < 1 || choice > len(names) {
		return fmt.Errorf("invalid choice")
	}
	return editCmd.RunE(nil, []string{names[choice-1]})
}
