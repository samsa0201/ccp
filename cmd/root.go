package cmd

import (
	"fmt"
	"os"

	"github.com/samsa0201/ccp/internal/config"
	"github.com/samsa0201/ccp/internal/launcher"
	"github.com/samsa0201/ccp/internal/profile"
	"github.com/samsa0201/ccp/internal/tui"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "ccp [profile] [-- claude-args...]",
	Short: "Claude Code Profiles — launch Claude Code with preset configurations",
	Long:  "ccp manages named profiles for Claude Code, each with its own environment variables and CLI flags.",
	Args:  cobra.ArbitraryArgs,
	RunE:  runRoot,
}

func Execute() error {
	return rootCmd.Execute()
}

func runRoot(cmd *cobra.Command, args []string) error {
	if err := config.EnsureDefault(); err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	var profileName string
	var extraArgs []string

	if len(args) > 0 {
		profileName = args[0]
		extraArgs = args[1:]
	}

	if profileName == "" {
		// Interactive loop: the TUI handles everything — the main list,
		// profile selection, the add form, and remove confirmation. Editor
		// flows (edit profile, open config) leave the TUI to run a blocking
		// editor, then restart it with a freshly loaded config so the
		// updated state is reflected.
		for {
			result, err := tui.Run(cfg)
			if err != nil {
				return err
			}

			switch result.Action {
			case tui.ActionNone:
				return nil
			case tui.ActionLaunch:
				return launchProfile(cfg, result.Profile, extraArgs)
			case tui.ActionAdd:
				if err := saveNewProfile(cfg, result.Profile, result.AddProfile); err != nil {
					return err
				}
			case tui.ActionEdit:
				if err := editProfile(cfg, result.Profile); err != nil {
					return err
				}
			case tui.ActionRemove:
				if err := removeProfile(cfg, result.Profile); err != nil {
					return err
				}
			case tui.ActionConfig:
				if err := runConfigOpen(); err != nil {
					return err
				}
			}

			// Any mutation (add/edit/remove/config) invalidates the loaded
			// config; reload before drawing the TUI again.
			cfg, err = config.Load()
			if err != nil {
				return fmt.Errorf("reloading config: %w", err)
			}
		}
	}

	if !cfg.HasProfile(profileName) {
		return fmt.Errorf("profile %q not found — run 'ccp list' to see available profiles", profileName)
	}

	return launchProfile(cfg, profileName, extraArgs)
}

func launchProfile(cfg *config.Config, name string, extraArgs []string) error {
	p := cfg.Profiles[name]

	if p.WorkingDir != "" {
		dir, err := profile.ResolveWorkingDir(p.WorkingDir)
		if err != nil {
			return err
		}
		if err := os.Chdir(dir); err != nil {
			return fmt.Errorf("changing to working_dir: %w", err)
		}
	}

	claudePath, err := launcher.FindClaude()
	if err != nil {
		return err
	}

	env := profile.BuildEnv(p)
	args := profile.BuildArgs(p, extraArgs)

	fmt.Fprintf(os.Stderr, "Launching Claude with profile %q...\n", name)
	return launcher.Launch(claudePath, args, env)
}

var Version = "dev"

func init() {
	rootCmd.Version = Version
}
