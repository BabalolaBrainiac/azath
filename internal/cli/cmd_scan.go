package cli

import (
	"fmt"

	"github.com/azathsh/azath/internal/git"
	"github.com/azathsh/azath/internal/scanner"
	"github.com/spf13/cobra"
)

func newScanCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "scan",
		Short: "Scan staged files for secrets",
		Long:  "Scans files that are staged for commit using git diff --cached.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !git.IsGitRepo() {
				return fmt.Errorf("not a git repository")
			}

			files, err := git.GetStagedFiles()
			if err != nil {
				return fmt.Errorf("failed to get staged files: %w", err)
			}

			if len(files) == 0 {
				fmt.Println("No staged files to scan.")
				return nil
			}

		findings := scanner.ScanFiles(files)

			if len(findings) > 0 {
				scanner.PrintFindings(findings)
				return fmt.Errorf("secrets detected in staged files")
			}

			fmt.Println("No secrets detected in staged files.")
			return nil
		},
	}
}
