// Package version provides version information for Azath.
// These variables are set at build time using ldflags.
package version

import (
	"fmt"
	"runtime"
)

// Build-time variables (injected via ldflags)
var (
	// Version is the semantic version of the build
	Version = "dev"

	// Commit is the git commit SHA
	Commit = "unknown"

	// Date is the build date in ISO8601 format
	Date = "unknown"

	// BuiltBy is the tool used to build the binary
	BuiltBy = "unknown"
)

// Info holds comprehensive version information
type Info struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	Date      string `json:"date"`
	BuiltBy   string `json:"built_by"`
	GoVersion string `json:"go_version"`
	Platform  string `json:"platform"`
}

// GetInfo returns complete version information
func GetInfo() Info {
	return Info{
		Version:   Version,
		Commit:    Commit,
		Date:      Date,
		BuiltBy:   BuiltBy,
		GoVersion: runtime.Version(),
		Platform:  fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH),
	}
}

// String returns a formatted version string
func (i Info) String() string {
	return fmt.Sprintf(
		"Azath v%s\n\n"+
		"Version:    %s\n"+
		"Commit:     %s\n"+
		"Built:      %s\n"+
		"Built by:   %s\n"+
		"Go version: %s\n"+
		"Platform:   %s\n",
		i.Version, i.Version, i.Commit, i.Date, i.BuiltBy, i.GoVersion, i.Platform,
	)
}

// Short returns a short version string (e.g., "v0.3.0")
func Short() string {
	return fmt.Sprintf("v%s", Version)
}

// Full returns a full version string including commit
func Full() string {
	return fmt.Sprintf("v%s-%s", Version, Commit)
}

// IsDev returns true if this is a development build
func IsDev() bool {
	return Version == "dev" || Version == ""
}
