package cli

import (
	"fmt"
	"os"

	"github.com/azathsh/azath/internal/scanner"
	"github.com/spf13/cobra"
)

func newCheckCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check <file or directory>",
		Short: "Check a specific file or directory for secrets",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := args[0]

			info, err := os.Stat(path)
			if err != nil {
				return fmt.Errorf("cannot access %s: %w", path, err)
			}

			var findings []scanner.Finding
			if info.IsDir() {
			findings, err = scanner.ScanDirectorySimple(path)
				if err != nil {
					return fmt.Errorf("scan failed: %w", err)
				}
			} else {
				findings = scanner.ScanFiles([]string{path})
				if err != nil {
					return fmt.Errorf("scan failed: %w", err)
				}
			}

			if err := outputResults(findings); err != nil {
				return err
			}

			if len(findings) > 0 {
				os.Exit(1)
			}

			fmt.Println("No secrets detected.")
			return nil
		},
	}
}
