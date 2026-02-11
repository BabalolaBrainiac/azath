package scanner

import (
	"fmt"
	"testing"
)

// PatternTestCase represents a test case for a pattern
type PatternTestCase struct {
	Name     string
	Input    string
	Expected bool
}

// TestAWSAccessKeyPattern tests AWS Access Key ID pattern
func TestAWSAccessKeyPattern(t *testing.T) {
	pattern := getPattern("AWS Access Key ID")
	if pattern == nil {
		t.Fatal("Pattern not found")
	}

	tests := []PatternTestCase{
		{"Valid AKIA key", "AKIA" + "IOSFODNN7EXAMPLE", true},
		{"Valid ASIA key", "ASIA" + "IOSFODNN7EXAMPLE", true},
		{"Valid AROA key", "AROA" + "IOSFODNN7EXAMPLE", true},
		{"Too short", "AKIA12345", false},
		{"Invalid prefix", "INVALIDIOSFODNN7EXAMPLE", false},
		{"Lowercase", "akiaiosfodnn7example", false},
		{"In assignment", `aws_access_key_id = "AKIA` + `IOSFODNN7EXAMPLE"`, true},
		{"Example placeholder", "AKIA" + "EXAMPLE1234567890", true},
	}

	runPatternTests(t, pattern, tests)
}

// TestGitHubTokenPattern tests GitHub token pattern
func TestGitHubTokenPattern(t *testing.T) {
	pattern := getPattern("GitHub Token")
	if pattern == nil {
		t.Fatal("Pattern not found")
	}

	tests := []PatternTestCase{
		{"Valid PAT", "ghp_" + "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", true},
		{"Valid OAuth", "gho_" + "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", true},
		{"Valid User-Server", "ghu_" + "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", true},
		{"Valid Server-Server", "ghs_" + "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", true},
		{"Fine-grained PAT", "github_pat_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", true},
		{"Too short", "ghp_123", false},
		{"No prefix", "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", false},
		{"Wrong prefix", "ghx_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", false},
	}

	runPatternTests(t, pattern, tests)
}

// TestStripeKeyPattern tests Stripe API key pattern
func TestStripeKeyPattern(t *testing.T) {
	livePattern := getPattern("Stripe API Key")
	testPattern := getPattern("Stripe Test Key")

	if livePattern == nil || testPattern == nil {
		t.Fatal("Patterns not found")
	}

	tests := []PatternTestCase{
		{"Live key", "sk_live_" + "abcdefghijklmnopqrstuvwx", true},
		{"Test key", "sk_test_" + "abcdefghijklmnopqrstuvwx", true},
		{"Too short", "sk_live_123", false},
		{"Wrong prefix", "sk_prod_abcdefghijklmnopqrstuvwx", false},
		{"Publishable key", "pk_live_abcdefghijklmnopqrstuvwx", false}, // Not matched by secret key pattern
	}

	runPatternTests(t, livePattern, tests)
	runPatternTests(t, testPattern, tests)
}

// TestOpenAIKeyPattern tests OpenAI API key pattern
func TestOpenAIKeyPattern(t *testing.T) {
	pattern := getPattern("OpenAI API Key")
	if pattern == nil {
		t.Fatal("Pattern not found")
	}

	tests := []PatternTestCase{
		{"Valid key", "sk-test-" + "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", true},
		{"Live key", "sk-live-" + "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", true},
		{"Project key", "sk-proj-" + "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", true},
		{"Too short", "sk-test-123", false},
		{"No prefix", "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", false},
	}

	runPatternTests(t, pattern, tests)
}

// TestJWTTokenPattern tests JWT token pattern
func TestJWTTokenPattern(t *testing.T) {
	pattern := getPattern("JWT Token")
	if pattern == nil {
		t.Fatal("Pattern not found")
	}

	validJWT := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c"

	tests := []PatternTestCase{
		{"Valid JWT", validJWT, true},
		{"Minimal JWT", "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.abc123", true},
		{"Not JWT", "not.a.jwt", false},
		{"Two parts only", "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0", false},
	}

	runPatternTests(t, pattern, tests)
}

// TestPrivateKeyPattern tests private key pattern
func TestPrivateKeyPattern(t *testing.T) {
	pattern := getPattern("Private Key")
	if pattern == nil {
		t.Fatal("Pattern not found")
	}

	tests := []PatternTestCase{
		{"RSA private key", "-----BEGIN RSA PRIVATE KEY-----", true},
		{"Generic private key", "-----BEGIN PRIVATE KEY-----", true},
		{"EC private key", "-----BEGIN EC PRIVATE KEY-----", true},
		{"DSA private key", "-----BEGIN DSA PRIVATE KEY-----", true},
		{"OpenSSH private key", "-----BEGIN OPENSSH PRIVATE KEY-----", true},
		{"PGP private key", "-----BEGIN PGP PRIVATE KEY BLOCK-----", true},
		{"Public key", "-----BEGIN PUBLIC KEY-----", false},
		{"Certificate", "-----BEGIN CERTIFICATE-----", false},
	}

	runPatternTests(t, pattern, tests)
}

// TestSlackTokenPattern tests Slack token pattern
func TestSlackTokenPattern(t *testing.T) {
	pattern := getPattern("Slack Token")
	if pattern == nil {
		t.Fatal("Pattern not found")
	}

	tests := []PatternTestCase{
		{"Bot token", "xoxb-" + "123456789012-123456789012-AbCdEfGhIjKlMnOpQrStUvWx", true},
		{"User token", "xoxp-" + "123456789012-123456789012-123456789012-AbCdEfGhIjKlMnOpQrStUvWxYzAbCdEfGhIj", true},
		{"App token", "xoxa-" + "123456789012-123456789012345678901234567890123456789012345", true},
		{"Refresh token", "xoxr-" + "AbCdEfGhIjKlMnOpQrStUvWxYzAbCdEfGhIjKlMnOpQrStUvWxYz", true},
		{"Invalid format", "slack_token_12345", false},
	}

	runPatternTests(t, pattern, tests)
}

// TestDatabaseConnectionPattern tests database connection string patterns
func TestDatabaseConnectionPattern(t *testing.T) {
	patterns := []*Pattern{
		getPattern("PostgreSQL Connection"),
		getPattern("MySQL Connection"),
		getPattern("MongoDB Connection"),
		getPattern("Redis URL"),
	}

	for _, pattern := range patterns {
		if pattern == nil {
			t.Fatal("Pattern not found")
		}
	}

	// Test PostgreSQL
	pgPattern := getPattern("PostgreSQL Connection")
	pgTests := []PatternTestCase{
		{"Full URL", "postgresql://user:pass@localhost:5432/dbname", true},
		{"Short URL", "postgres://user:pass@host/db", true},
		{"With params", "postgresql://user:pass@host/db?sslmode=require", true},
		{"No password", "postgresql://user@host/db", false},
	}
	runPatternTests(t, pgPattern, pgTests)

	// Test MongoDB
	mongoPattern := getPattern("MongoDB Connection")
	mongoTests := []PatternTestCase{
		{"Standard", "mongodb://user:pass@host:27017/db", true},
		{"SRV", "mongodb+srv://user:pass@cluster.mongodb.net/db", true},
	}
	runPatternTests(t, mongoPattern, mongoTests)
}

// TestGenericSecretPattern tests generic secret detection
func TestGenericSecretPattern(t *testing.T) {
	pattern := getPattern("Generic Secret")
	if pattern == nil {
		t.Fatal("Pattern not found")
	}

	tests := []PatternTestCase{
		{"Secret assignment", `secret = "my_secret_value"`, true},
		{"Password assignment", `password = "my_password"`, true},
		{"Passwd assignment", `passwd = "my_passwd"`, true},
		{"Pwd assignment", `pwd = "my_pwd"`, true},
		{"Too short", `password = "123"`, false},
		{"Empty", `password = ""`, false},
		{"Placeholder", `password = "your-password"`, true}, // Matches regex but filtered by false positive check
	}

	runPatternTests(t, pattern, tests)
}

// TestGenericAPIKeyPattern tests generic API key detection
func TestGenericAPIKeyPattern(t *testing.T) {
	pattern := getPattern("Generic API Key")
	if pattern == nil {
		t.Fatal("Pattern not found")
	}

	tests := []PatternTestCase{
		{"API key assignment", `api_key = "my_api_key_12345"`, true},
		{"APIKEY assignment", `APIKEY = "my_api_key_12345"`, true},
		{"Api-token assignment", `api-token = "my_token_12345"`, true},
		{"Too short", `api_key = "123"`, false},
		{"No quotes", `api_key = no_quotes`, false},
	}

	runPatternTests(t, pattern, tests)
}

// TestAllPatterns tests that all patterns compile and have valid regex
func TestAllPatterns(t *testing.T) {
	for _, pattern := range DefaultPatterns {
		t.Run(pattern.Name, func(t *testing.T) {
			if pattern.Regex == nil {
				t.Errorf("Pattern %s has nil regex", pattern.Name)
			}
			if pattern.Description == "" {
				t.Errorf("Pattern %s has empty description", pattern.Name)
			}
		})
	}
}

// TestPatternAccuracy measures false positive rate
func TestPatternAccuracy(t *testing.T) {
	// Safe test data that should NOT trigger most patterns
	safeData := []string{
		"const greeting = 'Hello, World!'",
		"// This is just a comment",
		`const config = { name: "test" }`,
		"function calculate(a, b) { return a + b; }",
		"import os",
		"package main",
		"<div>Hello</div>",
		"SELECT * FROM users WHERE id = 1",
		"README.md",
		"CONTRIBUTING.md",
		"const VERSION = '1.0.0'",
		"const PORT = 3000",
		"const DEBUG = true",
	}

	falsePositives := 0
	totalChecks := 0

	for _, data := range safeData {
		for _, pattern := range DefaultPatterns {
			totalChecks++
			if pattern.Regex.MatchString(data) {
				falsePositives++
				t.Logf("False positive: Pattern %q matched %q", pattern.Name, data)
			}
		}
	}

	falsePositiveRate := float64(falsePositives) / float64(totalChecks)
	t.Logf("False positive rate: %.2f%% (%d/%d)", falsePositiveRate*100, falsePositives, totalChecks)

	// Acceptable false positive rate should be less than 5%
	if falsePositiveRate > 0.05 {
		t.Errorf("False positive rate %.2f%% exceeds 5%% threshold", falsePositiveRate*100)
	}
}

// BenchmarkPatternMatching benchmarks individual pattern performance
func BenchmarkPatternMatching(b *testing.B) {
	content := `
const awsKey = "AKIA" + "IOSFODNN7EXAMPLE"
const githubToken = "ghp_" + "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
const stripeKey = "sk_live_" + "xxxxxxxxxxxxxxxxxxxxxxxx"
const password = "super_secret_password"
const apiKey = "api_key_12345678901234567890"
`

	for _, pattern := range DefaultPatterns {
		b.Run(pattern.Name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_ = pattern.Regex.MatchString(content)
			}
		})
	}
}

// BenchmarkAllPatterns benchmarks all patterns against content
func BenchmarkAllPatterns(b *testing.B) {
	content := `
const awsKey = "AKIA" + "IOSFODNN7EXAMPLE"
const githubToken = "ghp_" + "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
const stripeKey = "sk_live_" + "xxxxxxxxxxxxxxxxxxxxxxxx"
const jwt = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0"
const password = "super_secret_password"
`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, pattern := range DefaultPatterns {
			_ = pattern.Regex.MatchString(content)
		}
	}
}

// Helper functions

func getPattern(name string) *Pattern {
	for i := range DefaultPatterns {
		if DefaultPatterns[i].Name == name {
			return &DefaultPatterns[i]
		}
	}
	return nil
}

func runPatternTests(t *testing.T, pattern *Pattern, tests []PatternTestCase) {
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s/%s", pattern.Name, tt.Name), func(t *testing.T) {
			matched := pattern.Regex.MatchString(tt.Input)
			if matched != tt.Expected {
				t.Errorf("Pattern %q: input %q matched=%v, want=%v",
					pattern.Name, tt.Input, matched, tt.Expected)
			}
		})
	}
}

// TestGetCategoryFromPattern tests pattern categorization
func TestGetCategoryFromPattern(t *testing.T) {
	tests := []struct {
		pattern  string
		expected string
	}{
		{"Password Assignment", "Credentials"},
		{"Secret Assignment", "Credentials"},
		{"API Key", "API Keys"},
		{"Token", "API Keys"},
		{"Private Key", "Keys"},
		{"Connection String", "Database"},
		{"Config Secret", "Config"},
		{"Sensitive File", "Files"},
		{"High Entropy String", "High Entropy"},
		{"Unknown Pattern", "Other"},
	}

	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			result := getCategoryFromPattern(tt.pattern)
			if result != tt.expected {
				t.Errorf("getCategoryFromPattern(%q) = %q, want %q",
					tt.pattern, result, tt.expected)
			}
		})
	}
}

// TestAdvancedPatterns tests advanced pattern detection
func TestAdvancedPatterns(t *testing.T) {
	patterns := GetAllAdvancedPatterns()
	if len(patterns) == 0 {
		t.Fatal("No advanced patterns found")
	}

	// Test semantic patterns
	tests := []struct {
		name     string
		content  string
		expected bool
	}{
		{
			name:     "Password assignment",
			content:  `password = "super_secret_123"`,
			expected: true,
		},
		{
			name:     "Secret assignment",
			content:  `secret_key = "my_secret_key_123"`,
			expected: true,
		},
		{
			name:     "API key assignment",
			content:  `api_key = "my_api_key_12345678901234"`,
			expected: true,
		},
		{
			name:     "Token assignment",
			content:  `auth_token = "my_auth_token_12345678901234567890"`,
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found := false
			for _, pattern := range patterns {
				if pattern.Regex.MatchString(tt.content) {
					found = true
					break
				}
			}
			if found != tt.expected {
				t.Errorf("Expected match=%v, got=%v for content: %s",
					tt.expected, found, tt.content)
			}
		})
	}
}

// TestSensitiveFilePatterns tests sensitive file pattern matching
func TestSensitiveFilePatterns(t *testing.T) {
	tests := []struct {
		filename string
		expected bool
	}{
		{"id_rsa", true},
		{"id_dsa", true},
		{"id_ecdsa", true},
		{"id_ed25519", true},
		{".env", true},
		{".env.local", true},
		{".env.production", true},
		{"credentials.json", true},
		{"service-account.json", true},
		{"key.pem", true},
		{"cert.p12", true},
		{"config.json", false},
		{"main.go", false},
		{"README.md", false},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			found := false
			for _, pattern := range SensitiveFilePatterns {
				matched, _ := matchGlob(pattern.Pattern, tt.filename)
				if matched {
					found = true
					break
				}
			}
			if found != tt.expected {
				t.Errorf("SensitiveFilePatterns match for %q: got=%v, want=%v",
					tt.filename, found, tt.expected)
			}
		})
	}
}

// matchGlob is a simple glob matching helper
func matchGlob(pattern, name string) (bool, error) {
	// Simple implementation for testing
	if pattern == name {
		return true, nil
	}
	// Handle * wildcard
	if len(pattern) > 0 && pattern[0] == '*' {
		suffix := pattern[1:]
		if len(name) >= len(suffix) && name[len(name)-len(suffix):] == suffix {
			return true, nil
		}
	}
	return false, nil
}
