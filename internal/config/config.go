package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the .azath.yml configuration file
type Config struct {
	// Ignore patterns for files/directories to skip
	Ignore []string `yaml:"ignore"`

	// CustomPatterns for additional secret patterns
	CustomPatterns []CustomPattern `yaml:"custom_patterns"`

	// Allowlist for known safe patterns
	Allowlist []string `yaml:"allowlist"`
}

// CustomPattern defines a user-defined secret pattern
type CustomPattern struct {
	Name        string `yaml:"name"`
	Regex       string `yaml:"regex"`
	Description string `yaml:"description"`
}

// DefaultConfigName is the name of the config file
const DefaultConfigName = ".azath.yml"

// Load reads the configuration from .azath.yml if it exists
func Load() (*Config, error) {
	// Look for config in current directory and parents
	configPath, err := findConfig()
	if err != nil {
		// No config file found, return defaults
		return &Config{}, nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

// findConfig searches for .azath.yml in current and parent directories
func findConfig() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		configPath := filepath.Join(dir, DefaultConfigName)
		if _, err := os.Stat(configPath); err == nil {
			return configPath, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", os.ErrNotExist
		}
		dir = parent
	}
}

// ExampleConfig returns an example configuration file content
func ExampleConfig() string {
	return `# Azath Configuration
# Place this file as .azath.yml in your repository root

# Files/directories to ignore (glob patterns)
ignore:
  - "**/test/**"
  - "**/*_test.go"
  - "**/testdata/**"
  - "**/fixtures/**"
  - "**/mocks/**"
  - "**/.azath.yml"
  - "**.azath.yml"

# Custom patterns for your organization
custom_patterns:
  - name: "Internal API Key"
    regex: "company_[a-zA-Z0-9]{32}"
    description: "Internal company API key detected"

# Known safe patterns to skip (e.g., example keys in docs)
allowlist:
  - "sk-example-key-for-documentation"
  - "AKIAEXAMPLE1234567890"
`
}
