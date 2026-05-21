package cli

import (
	"fmt"

	"github.com/azathsh/azath/internal/version"
	"github.com/spf13/cobra"
)

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Azath %s\n", version.Version)
			fmt.Printf("  Commit: %s\n", version.Commit)
			fmt.Printf("  Built:  %s\n", version.Date)
			fmt.Printf("  By:     %s\n", version.BuiltBy)
		},
	}
}
