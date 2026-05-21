package cli

import (
	"fmt"

	"github.com/azathsh/azath/internal/cloud"
	"github.com/spf13/cobra"
)

func newPushCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "push",
		Short: "Push scan findings to Azath Cloud",
		Long:  "Uploads scan results to your Azath Cloud dashboard.",
		RunE: func(cmd *cobra.Command, args []string) error {
			state, err := cloud.GetAuthState()
			if err != nil || !state.LoggedIn {
				return fmt.Errorf("not logged in. Run 'azath login' first")
			}

			fmt.Println("Push is not yet implemented in this version.")
			return nil
		},
	}
}
