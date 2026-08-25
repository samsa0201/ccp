package cmd

import (
	"fmt"
	"os"

	"github.com/samsa0201/ccp/internal/config"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Open config file in $EDITOR",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.EnsureDefault(); err != nil {
			return err
		}
		return runConfigOpen()
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
}

func runConfigOpen() error {
	path := config.ConfigFile()
	fmt.Fprintf(os.Stderr, "Opening %s...\n", path)
	return config.OpenInEditor(path)
}
