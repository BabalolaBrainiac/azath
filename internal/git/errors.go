package git

import "errors"

// ErrNotGitRepo is returned when the current directory is not a git repository
var ErrNotGitRepo = errors.New("not a git repository")
