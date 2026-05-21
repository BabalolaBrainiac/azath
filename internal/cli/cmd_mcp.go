package cli

import (
	"fmt"

	"github.com/azathsh/azath/internal/mcp"
	"github.com/spf13/cobra"
)

func newMCPCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Start the MCP server for Claude Desktop integration",
		Long:  "Starts a Model Context Protocol server that allows Claude Desktop to scan code for secrets.",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Starting Azath MCP server...")
			return mcp.RunServer()
		},
	}
}
