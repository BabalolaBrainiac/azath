package git

import (
	"os/exec"
	"strings"
)

// GetStagedFiles returns a list of files staged for commit
func GetStagedFiles() ([]string, error) {
	// Get staged files that are Added, Copied, or Modified
	cmd := exec.Command("git", "diff", "--cached", "--name-only", "--diff-filter=ACM")
	output, err := cmd.Output()
	if err != nil {
		// Check if we're in a git repository
		checkCmd := exec.Command("git", "rev-parse", "--git-dir")
		if checkErr := checkCmd.Run(); checkErr != nil {
			return nil, ErrNotGitRepo
		}
		// Other error
		return nil, err
	}

	// Parse output
	files := strings.Split(strings.TrimSpace(string(output)), "\n")

	// Filter out empty strings
	var result []string
	for _, f := range files {
		if f != "" {
			result = append(result, f)
		}
	}

	return result, nil
}

// IsGitRepo checks if the current directory is within a git repository
func IsGitRepo() bool {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	return cmd.Run() == nil
}

// GetRepoRoot returns the root directory of the git repository
func GetRepoRoot() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}
