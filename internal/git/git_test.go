package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// setupGitRepo creates a temporary git repository for testing
func setupGitRepo(t *testing.T) string {
	t.Helper()
	tmpDir := t.TempDir()

	// Initialize git repo
	cmd := exec.Command("git", "init")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to init git repo: %v", err)
	}

	// Configure git user (required for commits)
	exec.Command("git", "config", "user.email", "test@test.com").Dir = tmpDir
	exec.Command("git", "config", "user.name", "Test User").Dir = tmpDir

	return tmpDir
}

// TestInstallHooks tests git hook installation
func TestInstallHooks(t *testing.T) {
	tmpDir := setupGitRepo(t)

	// Change to temp directory
	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	// Install hooks
	err := InstallHooks()
	if err != nil {
		t.Fatalf("Failed to install hooks: %v", err)
	}

	// Check that pre-commit hook was created
	hookPath := filepath.Join(tmpDir, ".git", "hooks", "pre-commit")
	if _, err := os.Stat(hookPath); os.IsNotExist(err) {
		t.Error("Pre-commit hook was not created")
	}

	// Check hook content
	content, err := os.ReadFile(hookPath)
	if err != nil {
		t.Fatalf("Failed to read hook file: %v", err)
	}

	if !strings.Contains(string(content), "azath") {
		t.Error("Pre-commit hook doesn't contain azath reference")
	}

	if !strings.Contains(string(content), "azath scan") {
		t.Error("Pre-commit hook doesn't run 'azath scan'")
	}
}

// TestInstallHooksBackup tests that existing hooks are backed up
func TestInstallHooksBackup(t *testing.T) {
	tmpDir := setupGitRepo(t)

	// Create existing pre-commit hook
	hooksDir := filepath.Join(tmpDir, ".git", "hooks")
	preCommitPath := filepath.Join(hooksDir, "pre-commit")
	existingContent := "#!/bin/sh\necho 'existing hook'\n"
	if err := os.WriteFile(preCommitPath, []byte(existingContent), 0755); err != nil {
		t.Fatalf("Failed to create existing hook: %v", err)
	}

	// Change to temp directory
	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	// Install hooks
	err := InstallHooks()
	if err != nil {
		t.Fatalf("Failed to install hooks: %v", err)
	}

	// Check that backup was created
	backupPath := preCommitPath + ".backup"
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		t.Error("Existing hook was not backed up")
	}

	// Verify backup content
	backupContent, err := os.ReadFile(backupPath)
	if err != nil {
		t.Fatalf("Failed to read backup file: %v", err)
	}

	if string(backupContent) != existingContent {
		t.Error("Backup content doesn't match original")
	}
}

// TestInstallHooksAlreadyInstalled tests installing when azath is already present
func TestInstallHooksAlreadyInstalled(t *testing.T) {
	tmpDir := setupGitRepo(t)

	// Create pre-commit hook with azath already installed
	hooksDir := filepath.Join(tmpDir, ".git", "hooks")
	preCommitPath := filepath.Join(hooksDir, "pre-commit")
	existingContent := "#!/bin/sh\n# Azath pre-commit hook\nazath scan\n"
	if err := os.WriteFile(preCommitPath, []byte(existingContent), 0755); err != nil {
		t.Fatalf("Failed to create existing hook: %v", err)
	}

	// Change to temp directory
	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	// Install hooks - should not fail and should not backup
	err := InstallHooks()
	if err != nil {
		t.Fatalf("Failed when hooks already installed: %v", err)
	}

	// Check that backup was NOT created (hook already has azath)
	backupPath := preCommitPath + ".backup"
	if _, err := os.Stat(backupPath); !os.IsNotExist(err) {
		t.Error("Backup was created when it shouldn't have been")
	}
}

// TestGetStagedFiles tests getting staged files
func TestGetStagedFiles(t *testing.T) {
	tmpDir := setupGitRepo(t)

	// Configure git
	exec.Command("git", "config", "user.email", "test@test.com").Dir = tmpDir
	exec.Command("git", "config", "user.name", "Test User").Dir = tmpDir

	// Change to temp directory
	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	// Create a test file
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test content"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Stage the file
	cmd := exec.Command("git", "add", "test.txt")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to stage file: %v", err)
	}

	// Get staged files
	files, err := GetStagedFiles()
	if err != nil {
		t.Fatalf("Failed to get staged files: %v", err)
	}

	if len(files) != 1 || files[0] != "test.txt" {
		t.Errorf("Expected ['test.txt'], got %v", files)
	}
}

// TestGetStagedFilesNoStaged tests when no files are staged
func TestGetStagedFilesNoStaged(t *testing.T) {
	tmpDir := setupGitRepo(t)

	// Change to temp directory
	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	// Get staged files without staging anything
	files, err := GetStagedFiles()
	if err != nil {
		t.Fatalf("Failed to get staged files: %v", err)
	}

	if len(files) != 0 {
		t.Errorf("Expected empty list, got %v", files)
	}
}

// TestGetStagedFilesNotGitRepo tests behavior when not in a git repo
func TestGetStagedFilesNotGitRepo(t *testing.T) {
	tmpDir := t.TempDir()

	// Change to non-git directory
	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	_, err := GetStagedFiles()
	if err != ErrNotGitRepo {
		t.Errorf("Expected ErrNotGitRepo, got: %v", err)
	}
}

// TestIsGitRepo tests the IsGitRepo function
func TestIsGitRepo(t *testing.T) {
	// Test in a git repo
	tmpDir := setupGitRepo(t)
	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	if !IsGitRepo() {
		t.Error("IsGitRepo() should return true in a git repo")
	}

	// Test outside a git repo
	nonGitDir := t.TempDir()
	os.Chdir(nonGitDir)

	if IsGitRepo() {
		t.Error("IsGitRepo() should return false outside a git repo")
	}
}

// TestGetRepoRoot tests getting the repository root
func TestGetRepoRoot(t *testing.T) {
	tmpDir := setupGitRepo(t)

	// Change to temp directory
	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	root, err := GetRepoRoot()
	if err != nil {
		t.Fatalf("Failed to get repo root: %v", err)
	}

	// On some systems the path might be different, so check it's not empty
	if root == "" {
		t.Error("Repo root should not be empty")
	}

	// Test from subdirectory
	subDir := filepath.Join(tmpDir, "src", "components")
	os.MkdirAll(subDir, 0755)
	os.Chdir(subDir)

	root, err = GetRepoRoot()
	if err != nil {
		t.Fatalf("Failed to get repo root from subdirectory: %v", err)
	}

	if root == "" {
		t.Error("Repo root from subdirectory should not be empty")
	}
}

// TestFindGitDir tests finding the .git directory
func TestFindGitDir(t *testing.T) {
	tmpDir := setupGitRepo(t)

	// Change to temp directory
	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	gitDir, err := findGitDir()
	if err != nil {
		t.Fatalf("Failed to find git dir: %v", err)
	}

	expectedGitDir := filepath.Join(tmpDir, ".git")
	if gitDir != expectedGitDir {
		t.Errorf("Expected git dir %s, got %s", expectedGitDir, gitDir)
	}

	// Test from subdirectory
	subDir := filepath.Join(tmpDir, "src", "components")
	os.MkdirAll(subDir, 0755)
	os.Chdir(subDir)

	gitDir, err = findGitDir()
	if err != nil {
		t.Fatalf("Failed to find git dir from subdirectory: %v", err)
	}

	if gitDir != expectedGitDir {
		t.Errorf("Expected git dir %s from subdirectory, got %s", expectedGitDir, gitDir)
	}
}

// TestFindGitDirNotRepo tests finding git dir when not in a repo
func TestFindGitDirNotRepo(t *testing.T) {
	tmpDir := t.TempDir()

	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	_, err := findGitDir()
	if err == nil {
		t.Error("Expected error when not in a git repo")
	}
}

// TestGetStagedFilesMultipleFiles tests staging multiple files
func TestGetStagedFilesMultipleFiles(t *testing.T) {
	tmpDir := setupGitRepo(t)

	// Configure git
	exec.Command("git", "config", "user.email", "test@test.com").Dir = tmpDir
	exec.Command("git", "config", "user.name", "Test User").Dir = tmpDir

	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	// Create multiple test files
	files := []string{"file1.txt", "file2.go", "file3.js"}
	for _, f := range files {
		path := filepath.Join(tmpDir, f)
		if err := os.WriteFile(path, []byte("content"), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
	}

	// Stage all files
	cmd := exec.Command("git", "add", ".")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to stage files: %v", err)
	}

	// Get staged files
	stagedFiles, err := GetStagedFiles()
	if err != nil {
		t.Fatalf("Failed to get staged files: %v", err)
	}

	if len(stagedFiles) != 3 {
		t.Errorf("Expected 3 staged files, got %d: %v", len(stagedFiles), stagedFiles)
	}
}

// TestGetStagedFilesDeletedFiles tests that deleted files are not included
func TestGetStagedFilesDeletedFiles(t *testing.T) {
	tmpDir := setupGitRepo(t)

	// Configure git
	exec.Command("git", "config", "user.email", "test@test.com").Dir = tmpDir
	exec.Command("git", "config", "user.name", "Test User").Dir = tmpDir

	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	// Create and commit a file
	testFile := filepath.Join(tmpDir, "to-delete.txt")
	if err := os.WriteFile(testFile, []byte("content"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	cmd := exec.Command("git", "add", "to-delete.txt")
	cmd.Dir = tmpDir
	cmd.Run()

	cmd = exec.Command("git", "commit", "-m", "initial")
	cmd.Dir = tmpDir
	cmd.Run()

	// Delete and stage the deletion
	os.Remove(testFile)
	cmd = exec.Command("git", "add", "--all")
	cmd.Dir = tmpDir
	cmd.Run()

	// Get staged files - deleted files should not be included
	stagedFiles, err := GetStagedFiles()
	if err != nil {
		t.Fatalf("Failed to get staged files: %v", err)
	}

	// The --diff-filter=ACM in GetStagedFiles excludes deleted files
	// So we should get empty list (or other modified files, but not the deleted one for scanning)
	for _, f := range stagedFiles {
		if f == "to-delete.txt" {
			t.Error("Deleted file should not be in staged files list")
		}
	}
}

// TestInstallHooksCreatesHooksDir tests that hooks directory is created if missing
func TestInstallHooksCreatesHooksDir(t *testing.T) {
	tmpDir := setupGitRepo(t)

	// Remove hooks directory
	hooksDir := filepath.Join(tmpDir, ".git", "hooks")
	os.RemoveAll(hooksDir)

	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	// Install hooks
	err := InstallHooks()
	if err != nil {
		t.Fatalf("Failed to install hooks: %v", err)
	}

	// Check that hooks directory was created
	if _, err := os.Stat(hooksDir); os.IsNotExist(err) {
		t.Error("Hooks directory was not created")
	}
}

// BenchmarkGetStagedFiles benchmarks getting staged files
func BenchmarkGetStagedFiles(b *testing.B) {
	tmpDir := b.TempDir()

	// Setup git repo
	cmd := exec.Command("git", "init")
	cmd.Dir = tmpDir
	cmd.Run()

	exec.Command("git", "config", "user.email", "test@test.com").Dir = tmpDir
	exec.Command("git", "config", "user.name", "Test User").Dir = tmpDir

	// Create test file
	testFile := filepath.Join(tmpDir, "test.txt")
	os.WriteFile(testFile, []byte("content"), 0644)

	cmd = exec.Command("git", "add", "test.txt")
	cmd.Dir = tmpDir
	cmd.Run()

	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = GetStagedFiles()
	}
}
