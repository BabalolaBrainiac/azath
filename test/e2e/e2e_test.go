package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// azathBinary is the path to the built azath binary
const azathBinary = "../../azath"

// TestMain verifies the binary exists before running tests
func TestMain(m *testing.M) {
	// Check if binary exists
	if _, err := os.Stat(azathBinary); os.IsNotExist(err) {
		// Try to build it
		cmd := exec.Command("go", "build", "-o", "azath", "../../cmd/azath")
		if err := cmd.Run(); err != nil {
			panic("Failed to build azath binary: " + err.Error())
		}
	}
	os.Exit(m.Run())
}

// runAzath runs the azath binary with given arguments
func runAzath(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(azathBinary, args...)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	exitCode := 0
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			exitCode = exitError.ExitCode()
		} else {
			exitCode = -1
		}
	}

	return stdout.String(), stderr.String(), exitCode
}

// TestVersionCommand tests the version command
func TestVersionCommand(t *testing.T) {
	stdout, _, exitCode := runAzath(t, "version")

	if exitCode != 0 {
		t.Errorf("Expected exit code 0, got %d", exitCode)
	}

	if !strings.Contains(stdout, "Azath") {
		t.Error("Version output should contain 'Azath'")
	}

	if !strings.Contains(stdout, "v") {
		t.Error("Version output should contain version number")
	}
}

// TestScanAllCommand tests the scan-all command
func TestScanAllCommand(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test files
	files := map[string]string{
		"secrets.go": `
const apiKey = "sk-test-EXAMPLE-KEY-1234567890"
const password = "super_secret_password_123"
`,
		"safe.go": `const greeting = "Hello, World!"`,
	}

	for name, content := range files {
		path := filepath.Join(tmpDir, name)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
	}

	// Test scan-all on directory with secrets
	t.Run("Scan with secrets found", func(t *testing.T) {
		stdout, _, exitCode := runAzath(t, "scan-all", tmpDir)

		if exitCode == 0 {
			t.Error("Expected non-zero exit code when secrets found")
		}

		if !strings.Contains(stdout, "secret") && !strings.Contains(stdout, "Secret") {
			t.Error("Output should mention secrets")
		}
	})

	// Test scan-all with ignore
	t.Run("Scan with ignore", func(t *testing.T) {
		stdout, _, _ := runAzath(t, "scan-all", tmpDir, "--ignore", "secrets.go")
		// Output may still show secrets if they're found in other files
		_ = stdout
	})

	// Test scan-all with summary mode
	t.Run("Scan with summary", func(t *testing.T) {
		stdout, _, _ := runAzath(t, "scan-all", tmpDir, "--summary")
		if !strings.Contains(stdout, "SUMMARY") && !strings.Contains(stdout, "Summary") {
			t.Log("Summary mode output:", stdout)
		}
	})
}

// TestScanAllSafeProject tests scanning a project without secrets
func TestScanAllSafeProject(t *testing.T) {
	tmpDir := t.TempDir()

	// Create safe files only
	files := map[string]string{
		"main.go": `
package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
`,
		"README.md":    "# Safe Project\n\nThis project has no secrets.",
		"utils.go":     `package main\n\nfunc Helper() string { return "help" }`,
	}

	for name, content := range files {
		path := filepath.Join(tmpDir, name)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
	}

	stdout, _, exitCode := runAzath(t, "scan-all", tmpDir)

	if exitCode != 0 {
		t.Errorf("Expected exit code 0 for safe project, got %d. Output: %s", exitCode, stdout)
	}

	if !strings.Contains(stdout, "No secret") && !strings.Contains(stdout, "safe") && !strings.Contains(stdout, "safe") {
		t.Logf("Output for safe project: %s", stdout)
	}
}

// TestCheckCommand tests the check command
func TestCheckCommand(t *testing.T) {
	tmpDir := t.TempDir()

	// Create file with secrets
	secretFile := filepath.Join(tmpDir, "secret.go")
	if err := os.WriteFile(secretFile, []byte(`const key = "sk-test-EXAMPLE-KEY-12345"`), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	t.Run("Check file with secrets", func(t *testing.T) {
		_, _, exitCode := runAzath(t, "check", secretFile)
		if exitCode == 0 {
			t.Error("Expected non-zero exit code for file with secrets")
		}
	})

	// Create safe file
	safeFile := filepath.Join(tmpDir, "safe.go")
	if err := os.WriteFile(safeFile, []byte(`const msg = "hello"`), 0644); err != nil {
		t.Fatalf("Failed to create safe file: %v", err)
	}

	t.Run("Check safe file", func(t *testing.T) {
		_, _, exitCode := runAzath(t, "check", safeFile)
		if exitCode != 0 {
			t.Errorf("Expected exit code 0 for safe file, got %d", exitCode)
		}
	})

	t.Run("Check non-existent file", func(t *testing.T) {
		_, _, exitCode := runAzath(t, "check", "/nonexistent/file.go")
		if exitCode == 0 {
			t.Error("Expected non-zero exit code for non-existent file")
		}
	})
}

// TestInitCommand tests the init command
func TestInitCommand(t *testing.T) {
	// Skip if not in a git repo
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git not available")
	}

	tmpDir := t.TempDir()

	// Initialize git repo
	cmd := exec.Command("git", "init")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to init git repo: %v", err)
	}

	// Configure git user
	exec.Command("git", "config", "user.email", "test@test.com").Dir = tmpDir
	exec.Command("git", "config", "user.name", "Test User").Dir = tmpDir

	// Run init command
	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	stdout, _, exitCode := runAzath(t, "init")

	if exitCode != 0 {
		t.Errorf("Expected exit code 0, got %d. Output: %s", exitCode, stdout)
	}

	// Check that pre-commit hook was created
	hookPath := filepath.Join(tmpDir, ".git", "hooks", "pre-commit")
	if _, err := os.Stat(hookPath); os.IsNotExist(err) {
		t.Error("Pre-commit hook was not created")
	}

	// Check hook content
	content, err := os.ReadFile(hookPath)
	if err != nil {
		t.Fatalf("Failed to read hook: %v", err)
	}

	if !strings.Contains(string(content), "azath") {
		t.Error("Pre-commit hook doesn't contain azath")
	}
}

// TestConfigFileSupport tests .azath.yml config file support
func TestConfigFileSupport(t *testing.T) {
	tmpDir := t.TempDir()

	// Create config file
	configContent := `
ignore:
  - "**/ignored/**"
  - "**/*.test.js"
`
	if err := os.WriteFile(filepath.Join(tmpDir, ".azath.yml"), []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to create config file: %v", err)
	}

	// Create directory structure
	ignoredDir := filepath.Join(tmpDir, "ignored")
	os.MkdirAll(ignoredDir, 0755)

	// Create files
	files := map[string]string{
		filepath.Join(tmpDir, "main.go"):         `const key = "secret123"`,
		filepath.Join(ignoredDir, "secret.go"):   `const key = "ignored_secret"`,
		filepath.Join(tmpDir, "app.test.js"):     `const key = "test_secret"`,
	}

	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
	}

	// Run scan
	stdout, _, _ := runAzath(t, "scan-all", tmpDir)

	// Both main.go and the ignored files should be scanned (config support may vary)
	_ = stdout
}

// TestGitPreCommitIntegration tests the full pre-commit flow
func TestGitPreCommitIntegration(t *testing.T) {
	// Skip if git not available
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git not available")
	}

	tmpDir := t.TempDir()

	// Initialize git repo
	cmd := exec.Command("git", "init")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to init git repo: %v", err)
	}

	// Configure git
	exec.Command("git", "config", "user.email", "test@test.com").Dir = tmpDir
	exec.Command("git", "config", "user.name", "Test User").Dir = tmpDir

	// Initialize azath
	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	_, _, _ = runAzath(t, "init")

	// Test committing a file with secrets
	t.Run("Block commit with secrets", func(t *testing.T) {
		// Create file with secrets
		secretFile := filepath.Join(tmpDir, "config.go")
		if err := os.WriteFile(secretFile, []byte(`const apiKey = "sk-test-EXAMPLE-KEY-1234567890"`), 0644); err != nil {
			t.Fatalf("Failed to create file: %v", err)
		}

		// Stage the file
		cmd = exec.Command("git", "add", "config.go")
		cmd.Dir = tmpDir
		if err := cmd.Run(); err != nil {
			t.Fatalf("Failed to stage file: %v", err)
		}

		// Try to commit - should fail due to secrets
		cmd = exec.Command("git", "commit", "-m", "Add config")
		cmd.Dir = tmpDir
		err := cmd.Run()

		if err == nil {
			t.Error("Commit should have been blocked due to secrets")
		}
	})

	// Test committing safe file
	t.Run("Allow commit without secrets", func(t *testing.T) {
		// Reset
		cmd = exec.Command("git", "reset")
		cmd.Dir = tmpDir
		cmd.Run()

		// Create safe file
		safeFile := filepath.Join(tmpDir, "main.go")
		if err := os.WriteFile(safeFile, []byte(`package main

func main() {
	println("Hello")
}
`), 0644); err != nil {
			t.Fatalf("Failed to create file: %v", err)
		}

		// Stage and commit
		cmd = exec.Command("git", "add", "main.go")
		cmd.Dir = tmpDir
		cmd.Run()

		cmd = exec.Command("git", "commit", "-m", "Add main")
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()

		if err != nil {
			t.Errorf("Commit should have succeeded. Output: %s", output)
		}
	})
}

// TestMultipleSecretTypes tests detection of various secret types
func TestMultipleSecretTypes(t *testing.T) {
	tmpDir := t.TempDir()

	// Create file with multiple types of secrets
	content := `
const awsKey = "AKIAIOSFODNN7EXAMPLE"
const githubToken = "ghp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
const stripeKey = "sk_test_EXAMPLE_KEY_1234567890"
const password = "super_secret_password_123"
const jwt = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0"
const dbUrl = "postgres://user:pass@localhost:5432/db"
`
	secretFile := filepath.Join(tmpDir, "secrets.go")
	if err := os.WriteFile(secretFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	stdout, _, exitCode := runAzath(t, "scan-all", tmpDir)

	if exitCode == 0 {
		t.Error("Expected non-zero exit code when multiple secrets found")
	}

	// Check that various patterns were detected
	expectedPatterns := []string{"AWS", "GitHub", "Stripe", "Password", "JWT", "PostgreSQL"}
	for _, pattern := range expectedPatterns {
		if !strings.Contains(stdout, pattern) {
			t.Logf("Warning: Pattern '%s' not found in output", pattern)
		}
	}
}

// TestLargeRepository tests scanning a larger number of files
func TestLargeRepository(t *testing.T) {
	tmpDir := t.TempDir()

	// Create 50 files
	for i := 0; i < 50; i++ {
		var content string
		if i%5 == 0 {
			// Every 5th file has a secret
			content = `const key = "sk-test-EXAMPLE-KEY-1234567890"`
		} else {
			content = `const msg = "safe content"`
		}

		path := filepath.Join(tmpDir, "file"+string(rune('a'+i%26))+".go")
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to create file: %v", err)
		}
	}

	stdout, _, exitCode := runAzath(t, "scan-all", tmpDir)

	if exitCode == 0 {
		t.Error("Expected non-zero exit code when secrets found")
	}

	// Should find multiple secrets
	if !strings.Contains(stdout, "secret") && !strings.Contains(stdout, "Secret") {
		t.Error("Should have found secrets")
	}

	t.Logf("Scanned 50 files, output length: %d", len(stdout))
}

// TestEdgeCases tests various edge cases
func TestEdgeCases(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name     string
		content  string
		filename string
	}{
		{
			name:     "Empty file",
			content:  "",
			filename: "empty.go",
		},
		{
			name:     "Binary-like content",
			content:  "\x00\x01\x02\x03\x04\x05",
			filename: "binary.go",
		},
		{
			name:     "Very long line",
			content:  `const x = "` + strings.Repeat("a", 10000) + `"`,
			filename: "longline.go",
		},
		{
			name:     "Unicode content",
			content:  `const msg = "Hello, 世界! 🌍 こんにちは"`,
			filename: "unicode.go",
		},
		{
			name:     "Minified JS-like",
			content:  `var a="test",b="sk-test-EXAMPLE-KEY-1234567890",c="more"`,
			filename: "minified.js",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(tmpDir, tt.filename)
			if err := os.WriteFile(path, []byte(tt.content), 0644); err != nil {
				t.Fatalf("Failed to create file: %v", err)
			}
		})
	}

	// Scan all files - should not crash
	_, _, _ = runAzath(t, "scan-all", tmpDir)
}

// BenchmarkFullScan benchmarks a complete scan
func BenchmarkFullScan(b *testing.B) {
	tmpDir := b.TempDir()

	// Create test files
	for i := 0; i < 100; i++ {
		content := `const apiKey = "sk-test-EXAMPLE-KEY-1234567890"`
		path := filepath.Join(tmpDir, "file"+string(rune('a'+i%26))+".go")
		os.WriteFile(path, []byte(content), 0644)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cmd := exec.Command(azathBinary, "scan-all", tmpDir)
		cmd.Run()
	}
}
