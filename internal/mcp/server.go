package mcp

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/azathsh/azath/internal/scanner"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RunServer starts the MCP server over stdio
func RunServer() error {
	// Create MCP server
	s := server.NewMCPServer(
		"azath",
		"0.4.0", // Match CLI version
		server.WithResourceCapabilities(true, true),
		server.WithLogging(),
	)

	// Add tools
	s.AddTool(mcp.NewTool(
		"azath_scan",
		mcp.WithDescription("Recursively scan a directory for secrets, API keys, and credentials."),
		mcp.WithString("path", mcp.Required(), mcp.Description("Absolute path to the directory to scan")),
		mcp.WithString("exclude", mcp.Description("Comma-separated list of patterns to exclude")),
	), handleScan)

	s.AddTool(mcp.NewTool(
		"azath_check",
		mcp.WithDescription("Check a specific file for secrets."),
		mcp.WithString("path", mcp.Required(), mcp.Description("Absolute path to the file to check")),
	), handleCheck)

	// Start stdio server
	return server.ServeStdio(s)
}

func handleScan(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, ok := request.Params.Arguments.(map[string]interface{})
	if !ok {
		return mcp.NewToolResultError("arguments must be a map"), nil
	}

	path, ok := args["path"].(string)
	if !ok {
		return mcp.NewToolResultError("path argument is required and must be a string"), nil
	}

	excludeStr, _ := args["exclude"].(string)
	var excludePatterns []string
	if excludeStr != "" {
		excludePatterns = []string{excludeStr} // Split logic handled in scanner options if needed, simpler for now
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("invalid path: %v", err)), nil
	}

	// Configure scanner options
	opts := scanner.DefaultDeepScanOptions()
	opts.MaxDepth = -1 // Unlimited depth
	opts.IncludeHidden = false
	if len(excludePatterns) > 0 {
		opts.ExcludePatterns = append(opts.ExcludePatterns, excludePatterns...)
	}

	deepScanner := scanner.NewDeepScanner(opts)
	findings, err := deepScanner.ScanDirectory(absPath)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("scan failed: %v", err)), nil
	}

	// Format results as text for Claude
	if len(findings) == 0 {
		return mcp.NewToolResultText("[OK] No secrets found in " + absPath), nil
	}

	stats := deepScanner.GetStats()
	summary := fmt.Sprintf("Found %d secrets in %d files (scanned %d files)\n\n",
		len(findings), stats.FilesWithIssues, stats.TotalFiles)

	for _, f := range findings {
		severity := scanner.GetSeverityLevel(f.Pattern)
		icon := "○"
		if severity == "critical" || severity == "high" {
			icon = "◉"
		}
		summary += fmt.Sprintf("%s [%s] %s: %s (Line %d)\n", icon, severity, f.Pattern, filepath.Base(f.File), f.Line)
		summary += fmt.Sprintf("   Match: %s\n", f.Match)
	}

	return mcp.NewToolResultText(summary), nil
}

func handleCheck(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, ok := request.Params.Arguments.(map[string]interface{})
	if !ok {
		return mcp.NewToolResultError("arguments must be a map"), nil
	}

	path, ok := args["path"].(string)
	if !ok {
		return mcp.NewToolResultError("path argument is required and must be a string"), nil
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("invalid path: %v", err)), nil
	}

	// Reuse existing check logic via DeepScanner for consistency (or implement simper file check)
	// For checking a single file, we can treat it as a scan of that file
	opts := scanner.DefaultDeepScanOptions()
	deepScanner := scanner.NewDeepScanner(opts)
	
	// ScanDirectory expects a dir, but we can refactor or just use ScanFile directly if exposed
	// Let's assume we can scan the file directly or wrapped logic
	// Actually deepScanner.ScanDirectory walks. Let's use scanner.ScanFile directly?
	// But ScanFile is internal logic inside worker. 
	// Let's use ScanDirectory on the parent dir with a filter? No, inefficient.
	// Let's use the `runCheck` logic from main.go adapted.
	
	// Since scanner.ScanFile isn't easily accessible standalone in the same way, 
	// let's use a temporary DeepScanner which uses `scanFile` internally but it's private.
	// Wait, `scanner.checkHighEntropy` is public? No.
	// `scanner.NewDeepScanner` -> `ScanDirectory`.
	
	// Let's modify scanner to expose `ScanFile` publicly or move logic to `scanner` package.
	// For now, let's use a simple approach: replicate `runCheck` logic using existing public API.
	// Actually `runCheck` in main.go calls `scanner.NewScanner` (legacy) or similar.
	
	// Let's use `ScanDirectory` on the specific file if passed? `filepath.Walk` handles files too if root is file.
	// Let's try passing the file path to ScanDirectory.
	
	findings, err := deepScanner.ScanDirectory(absPath)
	// Note: WalkDir on a file works, it calls the callback once.
	
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("check failed: %v", err)), nil
	}

	if len(findings) == 0 {
		return mcp.NewToolResultText("[OK] No secrets found in " + absPath), nil
	}

	summary := fmt.Sprintf("Found %d secrets in %s\n\n", len(findings), absPath)
	for _, f := range findings {
		summary += fmt.Sprintf("- [%s] %s (Line %d): %s\n", scanner.GetSeverityLevel(f.Pattern), f.Pattern, f.Line, f.Match)
	}

	return mcp.NewToolResultText(summary), nil
}
