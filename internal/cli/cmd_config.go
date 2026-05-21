package cli

import (
	"fmt"
	"os"

	"github.com/azathsh/azath/internal/config"
	"github.com/spf13/cobra"
)

func newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage Azath configuration",
		Long:  "View or generate Azath configuration files.",
	}

	showCmd := &cobra.Command{
		Use:   "show",
		Short: "Show current configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}
			fmt.Println("Configuration:")
			fmt.Printf("  Ignore patterns: %d\n", len(cfg.Ignore))
			fmt.Printf("  Custom patterns: %d\n", len(cfg.CustomPatterns))
			fmt.Printf("  Allowlist:       %d\n", len(cfg.Allowlist))
			return nil
		},
	}

	initCmd := &cobra.Command{
		Use:   "init",
		Short: "Generate a sample configuration file",
		RunE: func(cmd *cobra.Command, args []string) error {
			example := config.ExampleConfig()
			if err := os.WriteFile(".azath.yml", []byte(example), 0644); err != nil {
				return fmt.Errorf("failed to write config: %w", err)
			}
			fmt.Println("Created .azath.yml")
			return nil
		},
	}

	cmd.AddCommand(showCmd, initCmd)
	return cmd
}
