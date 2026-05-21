package cli

import (
	"fmt"
	"os"

	"github.com/azathsh/azath/internal/scanner"
	"github.com/spf13/cobra"
)

func newScanAllCmd() *cobra.Command {
	var excludeDirs []string

	cmd := &cobra.Command{
		Use:   "scan-all [path]",
		Short: "Deep scan a directory for secrets",
		Long:  "Recursively scans all files in the given path for secrets.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "."
			if len(args) > 0 {
				path = args[0]
			}

			findings, err := scanner.ScanDirectorySimple(path)
			if err != nil {
				return fmt.Errorf("scan failed: %w", err)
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

	cmd.Flags().StringSliceVar(&excludeDirs, "exclude", nil, "Additional directories to exclude")
	return cmd
}
