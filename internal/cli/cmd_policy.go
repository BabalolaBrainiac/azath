package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newPolicyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "policy",
		Short: "Manage security policies",
		Long:  "Create, list, and evaluate security policies for secret detection.",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List all policies",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Policies: (not yet implemented)")
			return nil
		},
	}

	createCmd := &cobra.Command{
		Use:   "create-defaults",
		Short: "Create default policies",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Default policies: (not yet implemented)")
			return nil
		},
	}

	cmd.AddCommand(listCmd, createCmd)
	return cmd
}
