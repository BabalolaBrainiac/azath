package cli

import (
	"fmt"

	"github.com/azathsh/azath/internal/cloud"
	"github.com/spf13/cobra"
)

func newLoginCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Authenticate with Azath Cloud",
		Long:  "Logs in to Azath Cloud for sync and dashboard access.",
		RunE: func(cmd *cobra.Command, args []string) error {
		store, err := cloud.NewTokenStore()
		if err != nil {
			return fmt.Errorf("failed to create token store: %w", err)
		}
		if store.Exists() {
				state, err := cloud.GetAuthState()
				if err == nil && state.LoggedIn {
					fmt.Printf("Already logged in as %s (%s tier).\n", state.Email, state.Tier)
					return nil
				}
			}

			fmt.Println("Login is not yet implemented in this version.")
			fmt.Println("Please visit https://azath.sh/dashboard to manage your account.")
			return nil
		},
	}
}
