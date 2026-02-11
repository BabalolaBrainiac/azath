package scanner

import (
	"fmt"
	"math"
	"testing"
)

// TestCalculateEntropy tests the entropy calculation function
func TestCalculateEntropy(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
		delta    float64
	}{
		// Empty string has zero entropy
		{"", 0, 0.001},
		// Single character has zero entropy
		{"a", 0, 0.001},
		// Uniform distribution of 2 chars: log2(2) = 1
		{"abababab", 1, 0.001},
		// Uniform distribution of 4 chars: log2(4) = 2
		{"abcdabcd", 2, 0.001},
		// Uniform distribution of 26 letters
		{"abcdefghijklmnopqrstuvwxyz", math.Log2(26), 0.001},
		// All same character has zero entropy
		{"aaaaaaaa", 0, 0.001},
		// Mixed case and numbers have higher entropy
		{"aBcD3fGhIjK4mNoPqRs5uVwXyZ6", 4.5, 0.5},
		// High randomness string
		{"x9K#mP2$vL8nQ1*wR4", 4.0, 0.5},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := calculateEntropy(tt.input)
			if math.Abs(result-tt.expected) > tt.delta {
				t.Errorf("calculateEntropy(%q) = %f, want %f (±%f)",
					tt.input, result, tt.expected, tt.delta)
			}
		})
	}
}

// TestExtractTokens tests token extraction from strings
func TestExtractTokens(t *testing.T) {
	tests := []struct {
		input            string
		expectedTokens   []string
		unexpectedTokens []string
	}{
		{
			input:            `const apiKey = "sk_test_` + `xxxxxxxxxxxxxxxxxxxxxxxx"`,
			expectedTokens:   []string{"sk_test_" + "xxxxxxxxxxxxxxxxxxxxxxxx"},
			unexpectedTokens: []string{"const", "apiKey"},
		},
		{
			input:            `password = "super_secret_password_123"`,
			expectedTokens:   []string{"super_secret_" + "password_123"},
			unexpectedTokens: []string{"password"},
		},
		{
			input:            `url = "https://api.example.com/v1/users"`,
			expectedTokens:   []string{"https", "api.example.com", "v1", "users"},
			unexpectedTokens: []string{},
		},
		{
			input:            `const short = "abc"`,
			expectedTokens:   []string{},
			unexpectedTokens: []string{"abc"}, // Too short
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			tokens := extractTokens(tt.input)
			tokenMap := make(map[string]bool)
			for _, token := range tokens {
				tokenMap[token] = true
			}

			for _, expected := range tt.expectedTokens {
				if !tokenMap[expected] {
					t.Errorf("Expected token %q not found in %v", expected, tokens)
				}
			}

			for _, unexpected := range tt.unexpectedTokens {
				if tokenMap[unexpected] {
					t.Errorf("Unexpected token %q found in %v", unexpected, tokens)
				}
			}
		})
	}
}

// TestIsLikelySecret tests secret likelihood detection
func TestIsLikelySecret(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		// Should be identified as secret
		{"aBcD3fGhIjK4mNoPqRs5uVwXyZ6", true},      // High complexity
		{"sk_test_" + "xxxxxxxxxxxxxxxxxxxxxxxx", true}, // API key pattern
		{"ghp_" + "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", true},
		{"super_secret_password_123", true},
		{"AKIAIOSFODNN7" + "EXAMPLE", true},

		// Should NOT be identified as secret
		{"short", false},                           // Too short
		{"hello world this is a test", false},      // Low complexity
		{"aaaaaaaaaaaaaaaaaaaaaaaaaa", false},      // All same char
		{"password123", false},                     // Too simple
		{"test@example.com", false},                // Email format
		{"example.com/api/v1", false},              // URL path
		{"2024-01-15T10:30:00Z", false},            // ISO timestamp
		{"1.2.3.4", false},                         // IP address
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := isLikelySecret(tt.input)
			if result != tt.expected {
				t.Errorf("isLikelySecret(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

// TestBase64Entropy tests Base64 entropy detection
func TestBase64Entropy(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		// Valid base64 with high entropy
		{"d2hhdGV2ZXIgeW91IHNheQ" + "==", true},
		{"aGVsbG8gd29ybGQ" + "=", true},
		{"VGhlIHF1aWNrIGJyb3duIGZveCBqdW1wcyBvdmVyIHRoZSBsYXp5IGRvZw" + "==", true},

		// Low entropy base64
		{"YWFhYWFhYWFhYWFhYWFhYQ==", false}, // "aaaaaaaaaaaaaaaaaaaa"

		// Not base64
		{"hello world", false},
		{"not-base64!@#", false},
		{"", false},

		// Short strings
		{"abc", false},
		{"d2hhdA==", false}, // "what" - too short
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := Base64Entropy(tt.input)
			if result != tt.expected {
				t.Errorf("Base64Entropy(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

// TestHexEntropy tests hex entropy detection
func TestHexEntropy(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		// Valid hex with high entropy (32+ chars)
		{"a1b2c3d4e5f678901234567890abcdef12345678", true},
		{"1234567890abcdef1234567890abcdef", true},

		// UUID format (should be filtered)
		{"550e8400-e29b-41d4-a716-446655440000", false},

		// Common hash lengths (should be filtered)
		{"5d41402abc4b2a76b9719d911017c592", false}, // MD5 length
		{"aaf4c61ddcc5e8a2dabede0f3b482cd9aea9434d", false}, // SHA1 length

		// Too short
		{"a1b2c3d4", false},

		// Not hex
		{"ghijklmnop", false},
		{"hello world", false},

		// Low entropy
		{"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := HexEntropy(tt.input)
			if result != tt.expected {
				t.Errorf("HexEntropy(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

// TestEntropyEdgeCases tests edge cases for entropy calculation
func TestEntropyEdgeCases(t *testing.T) {
	// Test very long strings
	longString := ""
	for i := 0; i < 1000; i++ {
		longString += "a"
	}
	entropy := calculateEntropy(longString)
	if entropy != 0 {
		t.Errorf("Long identical string should have 0 entropy, got %f", entropy)
	}

	// Test string with high variety
	highVariety := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()"
	entropy = calculateEntropy(highVariety)
	if entropy < 5.0 {
		t.Errorf("High variety string should have high entropy, got %f", entropy)
	}

	// Test Unicode (should handle gracefully)
	unicodeString := "Hello, 世界! 🌍"
	_ = calculateEntropy(unicodeString) // Should not panic
}

// BenchmarkCalculateEntropy benchmarks entropy calculation
func BenchmarkCalculateEntropy(b *testing.B) {
	testStrings := []string{
		"short",
		"aBcD3fGhIjK4mNoPqRs5uVwXyZ6",
		"super_secret_password_12345678901234567890",
	}

	for _, s := range testStrings {
		b.Run(fmt.Sprintf("len%d", len(s)), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_ = calculateEntropy(s)
			}
		})
	}
}

// BenchmarkExtractTokens benchmarks token extraction
func BenchmarkExtractTokens(b *testing.B) {
	content := `
const apiKey = "sk_test_` + `xxxxxxxxxxxxxxxxxxxxxxxx"
const githubToken = "ghp_` + `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
const password = "super_secret_password_123"
const url = "https://api.example.com/v1/users"
const config = { key: "value", secret: "hidden" }
`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = extractTokens(content)
	}
}

// BenchmarkIsLikelySecret benchmarks secret detection
func BenchmarkIsLikelySecret(b *testing.B) {
	testStrings := []string{
		"short",
		"aBcD3fGhIjK4mNoPqRs5uVwXyZ6",
		"sk_test_" + "xxxxxxxxxxxxxxxxxxxxxxxx",
		"ghp_" + "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, s := range testStrings {
			_ = isLikelySecret(s)
		}
	}
}

// FuzzCalculateEntropy fuzz tests entropy calculation
func FuzzCalculateEntropy(f *testing.F) {
	// Add seed corpus
	f.Add("hello")
	f.Add("aBcD3fGhIjK4mNoPqRs5uVwXyZ6")
	f.Add("sk-test-" + "xxxxxxxxxxxxxxxxxxxxxxxx")
	f.Add("")

	f.Fuzz(func(t *testing.T, input string) {
		// Should not panic on any input
		entropy := calculateEntropy(input)

		// Entropy should be non-negative
		if entropy < 0 {
			t.Errorf("Entropy should be non-negative, got %f", entropy)
		}

		// Entropy of empty string should be 0
		if len(input) == 0 && entropy != 0 {
			t.Errorf("Empty string entropy should be 0, got %f", entropy)
		}
	})
}


