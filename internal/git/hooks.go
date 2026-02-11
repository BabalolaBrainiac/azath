package git

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// InstallHooks installs the Azath pre-commit hook in the current git repository
func InstallHooks() error {
	// Find git directory
	gitDir, err := findGitDir()
	if err != nil {
		return err
	}

	hooksDir := filepath.Join(gitDir, "hooks")

	// Ensure hooks directory exists
	if err := os.MkdirAll(hooksDir, 0755); err != nil {
		return fmt.Errorf("failed to create hooks directory: %w", err)
	}

	// Create pre-commit hook
	preCommitPath := filepath.Join(hooksDir, "pre-commit")
	preCommitContent := `#!/bin/sh
# Azath pre-commit hook
# Scans staged files for secrets before allowing commit

# Run azath scan
azath scan

# Exit with the same code as azath
exit $?
`

	// Check if hook already exists
	if _, err := os.Stat(preCommitPath); err == nil {
		// Read existing hook
		existing, err := os.ReadFile(preCommitPath)
		if err == nil && strings.Contains(string(existing), "azath") {
			fmt.Println("✅ Azath hooks already installed")
			return nil
		}

		// Backup existing hook
		backupPath := preCommitPath + ".backup"
		if err := os.Rename(preCommitPath, backupPath); err != nil {
			return fmt.Errorf("failed to backup existing hook: %w", err)
		}
		fmt.Printf("📦 Backed up existing pre-commit hook to %s\n", backupPath)
	}

	// Write new hook
	if err := os.WriteFile(preCommitPath, []byte(preCommitContent), 0755); err != nil {
		return fmt.Errorf("failed to write pre-commit hook: %w", err)
	}

	fmt.Println()
	fmt.Println("🏰 \033[1;32mAzath initialized successfully!\033[0m")
	fmt.Println()
	fmt.Println("   Pre-commit hook installed at:")
	fmt.Printf("   \033[90m%s\033[0m\n", preCommitPath)
	fmt.Println()
	fmt.Println("   Your secrets are now protected. Every commit will be")
	fmt.Println("   scanned for API keys, tokens, and credentials.")
	fmt.Println()
	fmt.Println("   Commands:")
	fmt.Println("     \033[1mazath scan\033[0m        Manually scan staged files")
	fmt.Println("     \033[1mazath scan --force\033[0m  Bypass protection (not recommended)")
	fmt.Println()

	return nil
}

// findGitDir locates the .git directory
func findGitDir() (string, error) {
	// Start from current directory
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get current directory: %w", err)
	}

	// Walk up directory tree looking for .git
	for {
		gitPath := filepath.Join(dir, ".git")
		info, err := os.Stat(gitPath)
		if err == nil {
			if info.IsDir() {
				return gitPath, nil
			}
			// Handle git worktrees (gitdir file)
			content, err := os.ReadFile(gitPath)
			if err == nil && strings.HasPrefix(string(content), "gitdir:") {
				gitDir := strings.TrimSpace(strings.TrimPrefix(string(content), "gitdir:"))
				return gitDir, nil
			}
		}

		// Move up one directory
		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached root
			return "", fmt.Errorf("not a git repository (or any parent up to mount point)")
		}
		dir = parent
	}
}
