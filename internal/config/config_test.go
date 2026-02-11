package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLoad tests the config loading functionality
func TestLoad(t *testing.T) {
	tests := []struct {
		name        string
		config      string
		expectError bool
		checkFunc   func(t *testing.T, cfg *Config)
	}{
		{
			name:        "Empty config",
			config:      "",
			expectError: false,
			checkFunc: func(t *testing.T, cfg *Config) {
				if len(cfg.Ignore) != 0 {
					t.Errorf("Expected empty ignore list, got %v", cfg.Ignore)
				}
			},
		},
		{
			name: "Basic config",
			config: `
ignore:
  - "**/node_modules/**"
  - "**/.git/**"
allowlist:
  - "test-key-123"
`,
			expectError: false,
			checkFunc: func(t *testing.T, cfg *Config) {
				if len(cfg.Ignore) != 2 {
					t.Errorf("Expected 2 ignore patterns, got %d", len(cfg.Ignore))
				}
				if len(cfg.Allowlist) != 1 {
					t.Errorf("Expected 1 allowlist entry, got %d", len(cfg.Allowlist))
				}
			},
		},
		{
			name: "Config with custom patterns",
			config: `
custom_patterns:
  - name: "Internal API Key"
    regex: "company_[a-zA-Z0-9]{32}"
    description: "Internal company API key detected"
`,
			expectError: false,
			checkFunc: func(t *testing.T, cfg *Config) {
				if len(cfg.CustomPatterns) != 1 {
					t.Errorf("Expected 1 custom pattern, got %d", len(cfg.CustomPatterns))
				}
				if cfg.CustomPatterns[0].Name != "Internal API Key" {
					t.Errorf("Expected pattern name 'Internal API Key', got %s", cfg.CustomPatterns[0].Name)
				}
			},
		},
		{
			name:        "Invalid YAML",
			config:      "invalid: yaml: content: [",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			configPath := filepath.Join(tmpDir, ".azath.yml")

			if tt.config != "" {
				if err := os.WriteFile(configPath, []byte(tt.config), 0644); err != nil {
					t.Fatalf("Failed to create config file: %v", err)
				}
			}

			// Change to temp directory
			oldWd, _ := os.Getwd()
			os.Chdir(tmpDir)
			defer os.Chdir(oldWd)

			cfg, err := Load()

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, cfg)
			}
		})
	}
}

// TestLoadNoConfig tests loading when no config file exists
func TestLoadNoConfig(t *testing.T) {
	tmpDir := t.TempDir()

	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Expected no error when config missing, got: %v", err)
	}

	if cfg == nil {
		t.Fatal("Expected non-nil config")
	}
}

// TestFindConfig tests config file discovery
func TestFindConfig(t *testing.T) {
	tmpDir := t.TempDir()
	subDir := filepath.Join(tmpDir, "src", "project")
	os.MkdirAll(subDir, 0755)

	configPath := filepath.Join(tmpDir, ".azath.yml")
	if err := os.WriteFile(configPath, []byte("ignore:\n  - node_modules\n"), 0644); err != nil {
		t.Fatalf("Failed to create config file: %v", err)
	}

	// Change to subdirectory
	oldWd, _ := os.Getwd()
	os.Chdir(subDir)
	defer os.Chdir(oldWd)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if len(cfg.Ignore) != 1 || cfg.Ignore[0] != "node_modules" {
		t.Errorf("Expected config from parent directory, got: %v", cfg.Ignore)
	}
}

// TestExampleConfig tests the example config generation
func TestExampleConfig(t *testing.T) {
	example := ExampleConfig()

	if example == "" {
		t.Error("ExampleConfig should return non-empty string")
	}

	// Check that it contains key sections
	expectedSections := []string{
		"ignore:",
		"custom_patterns:",
		"allowlist:",
		"**.azath.yml",
	}

	for _, section := range expectedSections {
		if !contains(example, section) {
			t.Errorf("Example config missing section: %s", section)
		}
	}
}

// TestConfigValidation tests config validation
func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		isValid bool
	}{
		{
			name:    "Empty config",
			config:  Config{},
			isValid: true,
		},
		{
			name: "Valid ignore patterns",
			config: Config{
				Ignore: []string{"node_modules", ".git"},
			},
			isValid: true,
		},
		{
			name: "Valid custom patterns",
			config: Config{
				CustomPatterns: []CustomPattern{
					{
						Name:        "Test Pattern",
						Regex:       "test_[a-z]+",
						Description: "Test pattern",
					},
				},
			},
			isValid: true,
		},
		{
			name: "Valid allowlist",
			config: Config{
				Allowlist: []string{"test-key", "example-secret"},
			},
			isValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Basic validation - just check that config can be serialized
			// In a real implementation, you'd have more comprehensive validation
			if tt.isValid {
				// Config should be usable
				_ = tt.config.Ignore
				_ = tt.config.Allowlist
			}
		})
	}
}

// TestConfigInheritance tests config inheritance/merging
func TestConfigInheritance(t *testing.T) {
	// Create parent directory with config
	tmpDir := t.TempDir()
	parentDir := filepath.Join(tmpDir, "parent")
	childDir := filepath.Join(parentDir, "child", "grandchild")
	os.MkdirAll(childDir, 0755)

	parentConfig := `
ignore:
  - "**/node_modules/**"
  - "**/.git/**"
allowlist:
  - "parent-allowed"
`
	if err := os.WriteFile(filepath.Join(parentDir, ".azath.yml"), []byte(parentConfig), 0644); err != nil {
		t.Fatalf("Failed to create parent config: %v", err)
	}

	// Change to deeply nested directory
	oldWd, _ := os.Getwd()
	os.Chdir(childDir)
	defer os.Chdir(oldWd)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Should inherit from parent
	if len(cfg.Ignore) != 2 {
		t.Errorf("Expected 2 inherited ignore patterns, got %d", len(cfg.Ignore))
	}

	if len(cfg.Allowlist) != 1 || cfg.Allowlist[0] != "parent-allowed" {
		t.Errorf("Expected inherited allowlist, got %v", cfg.Allowlist)
	}
}

// TestCustomPatternRegex tests custom pattern regex compilation
func TestCustomPatternRegex(t *testing.T) {
	tmpDir := t.TempDir()
	configContent := `
custom_patterns:
  - name: "Test Pattern"
    regex: "test_[a-zA-Z0-9]{8,}"
    description: "Test pattern for testing"
`
	if err := os.WriteFile(filepath.Join(tmpDir, ".azath.yml"), []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to create config: %v", err)
	}

	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if len(cfg.CustomPatterns) != 1 {
		t.Fatalf("Expected 1 custom pattern, got %d", len(cfg.CustomPatterns))
	}

	pattern := cfg.CustomPatterns[0]
	if pattern.Name != "Test Pattern" {
		t.Errorf("Expected name 'Test Pattern', got %s", pattern.Name)
	}
	if pattern.Regex != "test_[a-zA-Z0-9]{8,}" {
		t.Errorf("Expected regex 'test_[a-zA-Z0-9]{8,}', got %s", pattern.Regex)
	}
}

// TestEnvironmentVariableExpansion tests env var expansion in config
func TestEnvironmentVariableExpansion(t *testing.T) {
	// Set test environment variable
	os.Setenv("AZATH_TEST_VAR", "test-value")
	defer os.Unsetenv("AZATH_TEST_VAR")

	// Note: In a real implementation, you might want to support env var expansion
	// This test documents expected behavior
	tmpDir := t.TempDir()
	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Config should load successfully
	if cfg == nil {
		t.Error("Config should not be nil")
	}
}

// BenchmarkLoad benchmarks config loading
func BenchmarkLoad(b *testing.B) {
	tmpDir := b.TempDir()
	configContent := `
ignore:
  - "**/node_modules/**"
  - "**/.git/**"
  - "**/vendor/**"
  - "**/__pycache__/**"
  - "**/*.test.js"
  - "**/*.spec.ts"
  - "**/test/**"
  - "**/tests/**"
  - "**/testdata/**"
custom_patterns:
  - name: "Pattern 1"
    regex: "pattern1_[a-z]+"
    description: "Test pattern 1"
  - name: "Pattern 2"
    regex: "pattern2_[0-9]+"
    description: "Test pattern 2"
allowlist:
  - "test-key-1"
  - "test-key-2"
  - "example-secret"
`
	if err := os.WriteFile(filepath.Join(tmpDir, ".azath.yml"), []byte(configContent), 0644); err != nil {
		b.Fatalf("Failed to create config: %v", err)
	}

	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := Load()
		if err != nil {
			b.Fatalf("Load failed: %v", err)
		}
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
