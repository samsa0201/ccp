package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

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

		fmt.Fprintf(os.Stderr, "Remove profile %q? (y/N): ", name)
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			answer := strings.TrimSpace(strings.ToLower(scanner.Text()))
			if answer != "y" && answer != "yes" {
				fmt.Fprintln(os.Stderr, "Cancelled.")
				return nil
			}
		}

		if err := cfg.RemoveProfile(name); err != nil {
			return err
		}

		if err := config.Save(cfg); err != nil {
			return err
		}

		fmt.Fprintf(os.Stderr, "Profile %q removed.\n", name)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
}

func runRemoveInteractive(cfg *config.Config) error {
	names := config.ProfileNames(cfg)
	if len(names) == 0 {
		return fmt.Errorf("no profiles to remove")
	}
	fmt.Fprintln(os.Stderr, "Select profile to remove:")
	for i, name := range names {
		fmt.Fprintf(os.Stderr, "  %d. %s\n", i+1, name)
	}
	fmt.Fprint(os.Stderr, "Choice: ")
	var choice int
	if _, err := fmt.Scan(&choice); err != nil || choice < 1 || choice > len(names) {
		return fmt.Errorf("invalid choice")
	}
	return removeCmd.RunE(nil, []string{names[choice-1]})
}
