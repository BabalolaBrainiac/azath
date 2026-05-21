package cli

import (
	"fmt"

	"github.com/azathsh/azath/internal/scanner"
	"github.com/spf13/cobra"
)

func newPatternsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "patterns",
		Short: "Manage detection patterns",
		Long:  "List, update, and inspect secret detection patterns.",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List all detection patterns",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Built-in patterns: %d\n\n", len(scanner.DefaultPatterns))
			for _, p := range scanner.DefaultPatterns {
				fmt.Printf("  %s\n", p.Name)
				fmt.Printf("    Category: %s\n", p.Category)
				fmt.Printf("    Severity: %s\n", p.Severity.String())
				fmt.Printf("    %s\n\n", p.Description)
			}
		},
	}

	versionCmd := &cobra.Command{
		Use:   "version",
		Short: "Show pattern database version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Pattern database: %d patterns across %d categories\n",
				len(scanner.DefaultPatterns), 12)
		},
	}

	cmd.AddCommand(listCmd, versionCmd)
	return cmd
}
