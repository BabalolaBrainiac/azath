package cli

import (
	"fmt"

	"github.com/azathsh/azath/internal/git"
	"github.com/spf13/cobra"
)

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Initialize Azath in your repository",
		Long:  "Installs git pre-commit hooks to scan for secrets before each commit.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := git.InstallHooks(); err != nil {
				return fmt.Errorf("failed to install hooks: %w", err)
			}
			fmt.Println("Azath pre-commit hook installed successfully.")
			fmt.Println("Run 'azath scan' to scan staged files, or 'azath scan-all .' to scan the entire repository.")
			return nil
		},
	}
}
