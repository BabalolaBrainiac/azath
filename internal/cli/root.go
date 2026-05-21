package cli

import (
	"github.com/spf13/cobra"
)

var (
	formatFlag    string
	configFlag    string
	noColorFlag   bool
	verboseFlag   bool
	profileFlag   bool
	jsonFlag      bool
)

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "azath",
		Short: "Azath - Protect your secrets from leaking into git",
		Long: `Azath is a blazing-fast secret scanner that detects API keys,
tokens, passwords, and credentials before they are committed to git.`,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentFlags().StringVar(&formatFlag, "format", "", "Output format: pretty, json, sarif, csv")
	root.PersistentFlags().StringVar(&configFlag, "config", "", "Path to config file")
	root.PersistentFlags().BoolVar(&noColorFlag, "no-color", false, "Disable colored output")
	root.PersistentFlags().BoolVar(&verboseFlag, "verbose", false, "Enable verbose output")
	root.PersistentFlags().BoolVar(&profileFlag, "profile", false, "Enable performance profiling")
	root.PersistentFlags().BoolVar(&jsonFlag, "json", false, "Output results as JSON")

	root.AddCommand(
		newInitCmd(),
		newScanCmd(),
		newScanAllCmd(),
		newCheckCmd(),
		newWatchCmd(),
		newVersionCmd(),
		newMCPCmd(),
		newLoginCmd(),
		newPushCmd(),
		newComplianceCmd(),
		newPolicyCmd(),
		newAuditCmd(),
		newConfigCmd(),
		newPatternsCmd(),
	)

	return root
}

func Execute() error {
	return newRootCmd().Execute()
}
