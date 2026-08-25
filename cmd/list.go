package cmd

import (
	"fmt"
	"sort"

	"github.com/samsa0201/ccp/internal/config"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all profiles",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.EnsureDefault(); err != nil {
			return err
		}
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		names := config.ProfileNames(cfg)
		sort.Strings(names)

		for _, name := range names {
			p := cfg.Profiles[name]
			if p.Description != "" {
				fmt.Printf("%-20s %s\n", name, p.Description)
			} else {
				fmt.Println(name)
			}
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
