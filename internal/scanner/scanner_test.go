package scanner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestScanFile tests the basic file scanning functionality
func TestScanFile(t *testing.T) {
	tests := []struct {
		name           string
		content        string
		expectedCount  int
		expectedTypes  []string
	}{
		{
			name: "AWS access key",
			content: `
aws_access_key_id = AKIA` + `IOSFODNN7EXAMPLE
aws_secret_access_key = wJalrXUtnFEMI/K7MDENG/bPxRfiCY` + `EXAMPLEKEY
`,
			expectedCount: 1,
			expectedTypes: []string{"AWS Access Key ID"},
		},
		{
			name: "GitHub token",
			content: `
const token = "ghp_` + `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
`,
			expectedCount: 1,
			expectedTypes: []string{"GitHub Token"},
		},
		{
			name: "Multiple secrets",
			content: `
const apiKey = "sk-test-` + `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
const githubToken = "ghp_` + `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
const password = "super_secret_` + `password_123"
`,
			expectedCount: 3,
			expectedTypes: []string{"OpenAI API Key", "GitHub Token", "Generic Secret"},
		},
		{
			name:          "No secrets",
			content:       `const greeting = "Hello, World!"`,
			expectedCount: 0,
			expectedTypes: nil,
		},
		{
			name: "JWT token",
			content: `
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJeyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c
`,
			expectedCount: 1,
			expectedTypes: []string{"JWT Token"},
		},
		{
			name: "Private key",
			content: `
-----BEGIN RSA PRIVATE KEY-----
MIIEpAIBAAKCAQEA0Z3VS5JJcds3xfn/ygWyF8PbnGy0AHB7MhgwMbRvI0MBZhpI
-----END RSA PRIVATE KEY-----
`,
			expectedCount: 1,
			expectedTypes: []string{"Private Key"},
		},
		{
			name: "Environment variable reference - safe",
			content: `
const apiKey = process.env.API_KEY
const secret = os.getenv('SECRET')
`,
			expectedCount: 0,
			expectedTypes: nil,
		},
		{
			name: "Comment with secret - safe",
			content: `
// This is a test: api_key = "should_not_detect"
# password = "also_safe"
/* secret = "in_comment" */
`,
			expectedCount: 0,
			expectedTypes: nil,
		},
		{
			name: "Placeholder values - safe",
			content: `
const apiKey = "your-api-key-here"
const password = "changeme"
const secret = "xxx"
`,
			expectedCount: 0,
			expectedTypes: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temp file
			tmpDir := t.TempDir()
			tmpFile := filepath.Join(tmpDir, "test.go")
			if err := os.WriteFile(tmpFile, []byte(tt.content), 0644); err != nil {
				t.Fatalf("Failed to create test file: %v", err)
			}

			findings := scanFile(tmpFile)

			if len(findings) != tt.expectedCount {
				t.Errorf("Expected %d findings, got %d", tt.expectedCount, len(findings))
				for _, f := range findings {
					t.Logf("  Finding: %s - %s", f.Pattern, f.Match)
				}
			}

			if tt.expectedTypes != nil {
				for i, expectedType := range tt.expectedTypes {
					if i < len(findings) && findings[i].Pattern != expectedType {
						t.Errorf("Expected finding %d to be %s, got %s", i, expectedType, findings[i].Pattern)
					}
				}
			}
		})
	}
}

// TestScanFilesConcurrent tests concurrent file scanning
func TestScanFilesConcurrent(t *testing.T) {
	tmpDir := t.TempDir()

	// Create multiple test files
	files := []struct {
		name    string
		content string
	}{
		{
			name: "file1.go",
			content: `
const awsKey = "AKIA` + `IOSFODNN7EXAMPLE"
`,
		},
		{
			name: "file2.js",
			content: `
const githubToken = "ghp_` + `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
`,
		},
		{
			name: "file3.py",
			content: `
STRIPE_KEY = "sk_test_` + `xxxxxxxxxxxxxxxxxxxxxxxx"
`,
		},
		{
			name: "safe.txt",
			content: `This file has no secrets`,
		},
	}

	var filePaths []string
	for _, f := range files {
		path := filepath.Join(tmpDir, f.name)
		if err := os.WriteFile(path, []byte(f.content), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
		filePaths = append(filePaths, path)
	}

	findings := ScanFiles(filePaths)

	// Should find at least 3 secrets (AWS, GitHub, Stripe)
	if len(findings) < 3 {
		t.Errorf("Expected at least 3 findings, got %d", len(findings))
		for _, f := range findings {
			t.Logf("  Finding: %s - %s", f.Pattern, f.Match)
		}
	}

	// Check that all files were scanned
	foundFiles := make(map[string]bool)
	for _, f := range findings {
		foundFiles[f.File] = true
	}

	if len(foundFiles) < 3 {
		t.Errorf("Expected findings from at least 3 files, got %d", len(foundFiles))
	}
}

// TestHighEntropyDetection tests high entropy string detection
func TestHighEntropyDetection(t *testing.T) {
	tests := []struct {
		name         string
		content      string
		shouldDetect bool
	}{
		{
			name:         "High entropy API key",
			content:      `const key = "aBcD3fGhIjK4mNoPqRs5uVwXyZ6"`,
			shouldDetect: true,
		},
		{
			name:         "Low entropy string",
			content:      `const message = "hello world this is a test"`,
			shouldDetect: false,
		},
		{
			name:         "Short string",
			content:      `const short = "abc123"`,
			shouldDetect: false,
		},
		{
			name:         "Base64-like string",
			content:      `const data = "d2hhdGV2ZXIgeW91IHNheQ=="`,
			shouldDetect: false, // Base64 padding reduces entropy score
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			tmpFile := filepath.Join(tmpDir, "test.go")
			if err := os.WriteFile(tmpFile, []byte(tt.content), 0644); err != nil {
				t.Fatalf("Failed to create test file: %v", err)
			}

			findings := scanFile(tmpFile)

			hasEntropyFinding := false
			for _, f := range findings {
				if f.Pattern == "High Entropy String" {
					hasEntropyFinding = true
					break
				}
			}

			if hasEntropyFinding != tt.shouldDetect {
				t.Errorf("Expected entropy detection=%v, got=%v", tt.shouldDetect, hasEntropyFinding)
			}
		})
	}
}

// TestFalsePositiveFiltering tests false positive filtering
func TestFalsePositiveFiltering(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		shouldFind  bool
		description string
	}{
		{
			name:        "Example placeholder",
			content:     `const apiKey = "your-api-key-example"`,
			shouldFind:  false,
			description: "Should skip example placeholders",
		},
		{
			name:        "Test value",
			content:     `const password = "test_password_123"`,
			shouldFind:  false,
			description: "Should skip test values",
		},
		{
			name:        "XXX placeholder",
			content:     `const secret = "xxx"`,
			shouldFind:  false,
			description: "Should skip XXX placeholders",
		},
		{
			name:        "TODO comment",
			content:     `// TODO: add password here`,
			shouldFind:  false,
			description: "Should skip TODO comments",
		},
		{
			name:        "Real secret",
			content:     `const password = "SuperSecret123!"`,
			shouldFind:  true,
			description: "Should detect real secrets",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			tmpFile := filepath.Join(tmpDir, "test.go")
			if err := os.WriteFile(tmpFile, []byte(tt.content), 0644); err != nil {
				t.Fatalf("Failed to create test file: %v", err)
			}

			findings := scanFile(tmpFile)
			found := len(findings) > 0

			if found != tt.shouldFind {
				t.Errorf("%s: expected find=%v, got=%v (findings: %d)",
					tt.description, tt.shouldFind, found, len(findings))
				for _, f := range findings {
					t.Logf("  Finding: %s - %s", f.Pattern, f.Match)
				}
			}
		})
	}
}

// TestShouldSkip tests file skipping logic
func TestShouldSkip(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
	}{
		{"image.jpg", true},
		{"photo.png", true},
		{"document.pdf", true},
		{"archive.zip", true},
		{"binary.exe", true},
		{"library.dll", true},
		{"node_modules/package.json", true},
		{".git/config", true},
		{"vendor/module.go", true},
		{"package-lock.json", true},
		{"yarn.lock", true},
		{"go.sum", true},
		{"main.go", false},
		{"config.yaml", false},
		{".env", false},
		{"README.md", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := shouldSkip(tt.path)
			if result != tt.expected {
				t.Errorf("shouldSkip(%q) = %v, want %v", tt.path, result, tt.expected)
			}
		})
	}
}

// TestIsLikelyFalsePositive tests the false positive detection
func TestIsLikelyFalsePositive(t *testing.T) {
	tests := []struct {
		line     string
		expected bool
	}{
		{"// comment with api_key", true},
		{"# another comment", true},
		{"const x = 1 // inline", false}, // Just has comment at end
		{"const key = 'example'", true},
		{"const key = 'placeholder'", true},
		{"const key = 'your-api-key'", true},
		{"const key = 'changeme'", true},
		{"const key = 'real_secret_123'", false},
		{"", true},                            // Empty line
		{"   ", true},                         // Whitespace only
		{"const key = 'xxx'", true},           // XXX placeholder
		{"const key = '...'", true},           // Ellipsis placeholder
		{"const key = 'test_value'", true},    // Test value
		{"const key = 'fake_secret'", true},   // Fake value
		{"const key = 'mock_api_key'", true},  // Mock value
		{"const key = 'todo_implement'", true}, // TODO placeholder
	}

	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			result := isLikelyFalsePositive(tt.line)
			if result != tt.expected {
				t.Errorf("isLikelyFalsePositive(%q) = %v, want %v", tt.line, result, tt.expected)
			}
		})
	}
}

// TestIsEnvVarReference tests environment variable reference detection
func TestIsEnvVarReference(t *testing.T) {
	tests := []struct {
		line     string
		expected bool
	}{
		{"process.env.API_KEY", true},
		{"os.getenv('SECRET')", true},
		{"os.environ['KEY']", true},
		{"getenv('VAR')", true},
		{"System.getenv('VAR')", true},
		{"Environment.GetEnvironmentVariable('VAR')", true},
		{"const key = 'hardcoded_secret'", false},
		{"const x = someFunction(apiKey)", true}, // Variable reference, not hardcoded
	}

	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			result := isEnvVarReference(tt.line)
			if result != tt.expected {
				t.Errorf("isEnvVarReference(%q) = %v, want %v", tt.line, result, tt.expected)
			}
		})
	}
}

// TestRedact tests the redaction function
func TestRedact(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"short", "****"},
		{"AKIAIOSFODNN7EXAMPLE", "AK**...**MPLE"},
		{"ghp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", "gh**...**xxxx"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := redact(tt.input)
			if result != tt.expected {
				t.Errorf("redact(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

// TestGetSeverityLevel tests severity classification
func TestGetSeverityLevel(t *testing.T) {
	tests := []struct {
		pattern  string
		expected string
	}{
		{"Password Assignment", "critical"},
		{"Private Key", "critical"},
		{"API Key", "high"},
		{"Token", "high"},
		{"JWT Token", "high"},
		{"Hostname", "medium"},
		{"Internal IP Address", "medium"},
		{"Unknown Pattern", "low"},
	}

	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			result := GetSeverityLevel(tt.pattern)
			if result != tt.expected {
				t.Errorf("GetSeverityLevel(%q) = %q, want %q", tt.pattern, result, tt.expected)
			}
		})
	}
}

// TestDeduplicateFindings tests finding deduplication
func TestDeduplicateFindings(t *testing.T) {
	findings := []Finding{
		{File: "test.go", Line: 1, Pattern: "AWS Key", Match: "AKIA..."},
		{File: "test.go", Line: 1, Pattern: "AWS Key", Match: "AKIA..."}, // Duplicate
		{File: "test.go", Line: 2, Pattern: "AWS Key", Match: "AKIB..."}, // Different line
		{File: "test2.go", Line: 1, Pattern: "AWS Key", Match: "AKIA..."}, // Different file
		{File: "test.go", Line: 1, Pattern: "GitHub Token", Match: "ghp..."}, // Different pattern
	}

	deduplicated := deduplicateFindings(findings)

	if len(deduplicated) != 4 {
		t.Errorf("Expected 4 unique findings, got %d", len(deduplicated))
	}
}

// TestFindingRedactionInOutput tests that findings are properly redacted
func TestFindingRedactionInOutput(t *testing.T) {
	secret := "sk-live-abcdefghijklmnopqrstuvwxyz123456"
	content := `const stripeKey = "` + secret + `"`

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.js")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	findings := scanFile(tmpFile)

	if len(findings) == 0 {
		t.Fatal("Expected to find a secret")
	}

	// Check that the secret is redacted in the output
	for _, f := range findings {
		if strings.Contains(f.Match, secret) {
			t.Errorf("Secret was not redacted in finding: %s", f.Match)
		}
		if !strings.Contains(f.Match, "**") && !strings.Contains(f.Match, "****") {
			t.Errorf("Finding does not appear to be redacted: %s", f.Match)
		}
	}
}

// BenchmarkScanLargeRepository benchmarks scanning many files
func BenchmarkScanLargeRepository(b *testing.B) {
	// Create a temporary directory with many files
	tmpDir := b.TempDir()

	// Create 100 files with various content
	for i := 0; i < 100; i++ {
		content := `
const apiKey = "sk-test-` + `xxxxxxxxxxxxxxxxxxxxxxxx"
const githubToken = "ghp_` + `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
const awsKey = "AKIA` + `IOSFODNN7EXAMPLE"
`
		filename := filepath.Join(tmpDir, "file"+string(rune('a'+i%26))+".go")
		if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
			b.Fatalf("Failed to create test file: %v", err)
		}
	}

	// Get all files
	files, _ := filepath.Glob(filepath.Join(tmpDir, "*.go"))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ScanFiles(files)
	}
}

// BenchmarkScanFile benchmarks single file scanning
func BenchmarkScanFile(b *testing.B) {
	content := `
const apiKey = "sk-test-` + `xxxxxxxxxxxxxxxxxxxxxxxx"
const githubToken = "ghp_` + `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
const awsKey = "AKIA` + `IOSFODNN7EXAMPLE"
const password = "super_secret_` + `password_123"
const jwt = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.` + `eyJzdWIiOiIxMjM0NTY3ODkwIn0"
`
	tmpDir := b.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.go")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		b.Fatalf("Failed to create test file: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = scanFile(tmpFile)
	}
}

// FuzzScanFile uses fuzzing to test the scanner
func FuzzScanFile(f *testing.F) {
	// Add seed corpus
	f.Add("const apiKey = \"sk-test-" + "12345\"")
	f.Add("password = \"secret123\"")
	f.Add("// This is a comment")
	f.Add("AKIA" + "IOSFODNN7EXAMPLE")

	f.Fuzz(func(t *testing.T, content string) {
		tmpDir := t.TempDir()
		tmpFile := filepath.Join(tmpDir, "fuzz.go")
		if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
			t.Skip("Failed to create test file")
		}

		// Should not panic
		_ = scanFile(tmpFile)
	})
}

// TestScanFilesAdvanced tests the advanced scanning functionality
func TestScanFilesAdvanced(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test files
	files := map[string]string{
		"config.json": `{"api_key": "sk-test-` + `xxxxxxxxxxxxxxxxxxxxxxxx", "password": "secret123"}`,
		".env":        `STRIPE_KEY=sk_test_` + `xxxxxxxxxxxxxxxxxxxxxxxx\nGITHUB_TOKEN=ghp_` + `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`,
		"app.yaml":    `database:\n  password: "db_password_123"`,
		"id_rsa":      "-----BEGIN OPENSSH PRIVATE KEY-----\ntest-key-content\n-----END OPENSSH PRIVATE KEY-----",
	}

	var filePaths []string
	for name, content := range files {
		path := filepath.Join(tmpDir, name)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
		filePaths = append(filePaths, path)
	}

	findings := ScanFilesAdvanced(filePaths)

	// Should find multiple secrets
	if len(findings) < 3 {
		t.Errorf("Expected at least 3 findings, got %d", len(findings))
		for _, f := range findings {
			t.Logf("  Finding: %s - %s", f.Pattern, f.Match)
		}
	}

	// Check for sensitive file detection
	foundSensitiveFile := false
	for _, f := range findings {
		if f.Pattern == "Sensitive File" {
			foundSensitiveFile = true
			break
		}
	}

	if !foundSensitiveFile {
		t.Error("Expected to find sensitive file (id_rsa)")
	}
}
