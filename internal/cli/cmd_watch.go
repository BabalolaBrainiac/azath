package cli

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/azathsh/azath/internal/watcher"
	"github.com/spf13/cobra"
)

func newWatchCmd() *cobra.Command {
	var configOnly bool
	var lowResource bool

	cmd := &cobra.Command{
		Use:   "watch [path]",
		Short: "Watch files for secrets in real-time",
		Long:  "Monitors files for changes and scans them automatically.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "."
			if len(args) > 0 {
				path = args[0]
			}

			var cfg watcher.WatcherConfig
			switch {
			case configOnly:
				cfg = watcher.ConfigOnlyWatcherConfig()
			case lowResource:
				cfg = watcher.LowResourceWatcherConfig()
			default:
				cfg = watcher.DefaultWatcherConfig()
			}

			w, err := watcher.New(cfg)
			if err != nil {
				return fmt.Errorf("failed to create watcher: %w", err)
			}

			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

		go func() {
			<-sigCh
			fmt.Println("\nStopping watcher...")
		}()

			fmt.Printf("Watching %s for secrets...\n", path)
			return w.Watch(path)
		},
	}

	cmd.Flags().BoolVar(&configOnly, "config-only", false, "Watch only config files (.env, .yaml, .json)")
	cmd.Flags().BoolVar(&lowResource, "low-resource", false, "Use low-resource mode (slower, less CPU)")
	return cmd
}
