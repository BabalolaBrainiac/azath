package cli

import (
	"fmt"

	"github.com/azathsh/azath/internal/audit"
	"github.com/spf13/cobra"
)

func newAuditCmd() *cobra.Command {
	var logPath string

	cmd := &cobra.Command{
		Use:   "audit",
		Short: "View audit logs",
		Long:  "View and verify the integrity of audit logs.",
		RunE: func(cmd *cobra.Command, args []string) error {
			report, err := audit.VerifyIntegrity(logPath, "")
			if err != nil {
				return fmt.Errorf("audit verification failed: %w", err)
			}

			fmt.Printf("Audit Log Integrity Report\n")
			fmt.Printf("  Total events:   %d\n", report.TotalEvents)
			fmt.Printf("  Valid:          %d\n", report.ValidEvents)
			fmt.Printf("  Invalid:        %d\n", report.InvalidEvents)
			if report.InvalidEvents > 0 {
				fmt.Println("  Invalid events:")
				for _, ev := range report.Events {
					if !ev.Valid {
						fmt.Printf("    - Line %d: %s (EventID: %s)\n", ev.Line, ev.Error, ev.EventID)
					}
				}
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&logPath, "log", "", "Path to audit log file")
	_ = cmd.MarkFlagRequired("log")
	return cmd
}
