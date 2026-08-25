package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/samsa0201/ccp/internal/config"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <name>",
	Short: "Add a new profile",
	Args:  cobra.ExactArgs(1),
	RunE:  runAdd,
}

func init() {
	rootCmd.AddCommand(addCmd)
}

func runAdd(cmd *cobra.Command, args []string) error {
	scanner := bufio.NewScanner(os.Stdin)

	var name string
	if len(args) > 0 {
		name = args[0]
	} else {
		fmt.Fprint(os.Stderr, "Profile name: ")
		if scanner.Scan() {
			name = strings.TrimSpace(scanner.Text())
		}
	}

	if err := config.ValidateProfileName(name); err != nil {
		return err
	}

	if err := config.EnsureDefault(); err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	fmt.Fprint(os.Stderr, "Description: ")
	var desc string
	if scanner.Scan() {
		desc = strings.TrimSpace(scanner.Text())
	}

	env := map[string]string{}

	if name != "default" {
		fmt.Fprintln(os.Stderr, "\n── Required ──────────────────────────")

		for {
			fmt.Fprint(os.Stderr, "Base URL (ANTHROPIC_BASE_URL): ")
			if scanner.Scan() {
				v := strings.TrimSpace(scanner.Text())
				if v != "" {
					env["ANTHROPIC_BASE_URL"] = v
					break
				}
				fmt.Fprintln(os.Stderr, "Base URL is required.")
			}
		}

		for {
			fmt.Fprint(os.Stderr, "API Key (ANTHROPIC_API_KEY): ")
			if scanner.Scan() {
				v := strings.TrimSpace(scanner.Text())
				if v != "" {
					env["ANTHROPIC_API_KEY"] = v
					break
				}
				fmt.Fprintln(os.Stderr, "API Key is required.")
			}
		}

		fmt.Fprintln(os.Stderr, "\n── Model (optional) ──────────────────")
		fmt.Fprint(os.Stderr, "Model (ANTHROPIC_MODEL) [enter to skip]: ")
		var mainModel string
		if scanner.Scan() {
			mainModel = strings.TrimSpace(scanner.Text())
			if mainModel != "" {
				env["ANTHROPIC_MODEL"] = mainModel
			}
		}

		if mainModel != "" {
			fmt.Fprintln(os.Stderr, "\n── Sub-model tiers (defaults to main model, enter to override) ──")
			tiers := []struct{ label, key string }{
				{"Opus model", "ANTHROPIC_DEFAULT_OPUS_MODEL"},
				{"Sonnet model", "ANTHROPIC_DEFAULT_SONNET_MODEL"},
				{"Haiku model", "ANTHROPIC_DEFAULT_HAIKU_MODEL"},
			}
			for _, t := range tiers {
				fmt.Fprintf(os.Stderr, "%s (%s) [%s]: ", t.label, t.key, mainModel)
				if scanner.Scan() {
					v := strings.TrimSpace(scanner.Text())
					if v != "" {
						env[t.key] = v
					} else {
						env[t.key] = mainModel
					}
				}
			}
		}

		fmt.Fprintln(os.Stderr, "\n── Additional env vars (KEY=VALUE, empty to finish) ──")
	} else {
		fmt.Fprintln(os.Stderr, "Environment variables (KEY=VALUE, empty line to finish):")
	}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			break
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			fmt.Fprintf(os.Stderr, "Invalid format, use KEY=VALUE: %q\n", line)
			continue
		}
		env[parts[0]] = parts[1]
	}

	var flags []string
	fmt.Fprintln(os.Stderr, "Claude CLI flags (e.g. --effort high, empty line to finish):")
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			break
		}
		flags = append(flags, strings.Fields(line)...)
	}

	fmt.Fprint(os.Stderr, "Working directory (empty for none): ")
	var workDir string
	if scanner.Scan() {
		workDir = strings.TrimSpace(scanner.Text())
	}

	p := config.Profile{
		Description: desc,
		WorkingDir:  workDir,
	}
	if len(env) > 0 {
		p.Env = env
	}
	if len(flags) > 0 {
		p.Flags = flags
	}

	if err := cfg.AddProfile(name, p); err != nil {
		return err
	}

	if err := config.Save(cfg); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "Profile %q added.\n", name)
	return nil
}
