package scanner

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode"
)

// TokenType represents the type of token detected
type TokenType int

const (
	TokenTypeUnknown TokenType = iota
	TokenTypeAPIKey
	TokenTypePassword
	TokenTypeToken
	TokenTypeSecret
	TokenTypePrivateKey
	TokenTypeConnectionString
	TokenTypeCertificate
	TokenTypeHash
	TokenTypeHighEntropy
)

func (t TokenType) String() string {
	switch t {
	case TokenTypeAPIKey:
		return "api_key"
	case TokenTypePassword:
		return "password"
	case TokenTypeToken:
		return "token"
	case TokenTypeSecret:
		return "secret"
	case TokenTypePrivateKey:
		return "private_key"
	case TokenTypeConnectionString:
		return "connection_string"
	case TokenTypeCertificate:
		return "certificate"
	case TokenTypeHash:
		return "hash"
	case TokenTypeHighEntropy:
		return "high_entropy"
	default:
		return "unknown"
	}
}

// EntropyResult contains entropy analysis results
type EntropyResult struct {
	Token         string
	Entropy       float64
	TokenType     TokenType
	Confidence    float64 // 0.0 - 1.0
	CharSetSize   int
	IsRandom      bool
	IsEncoded     bool
	EncodingType  string
}

// calculateEntropy computes Shannon entropy of a string
// Shannon entropy H(X) = -Σ p(x) * log₂(p(x))
func calculateEntropy(s string) float64 {
	if len(s) == 0 {
		return 0
	}

	// Count character frequencies
	freq := make(map[rune]int)
	for _, char := range s {
		freq[char]++
	}

	// Calculate Shannon entropy
	var entropy float64
	length := float64(len(s))

	for _, count := range freq {
		if count > 0 {
			p := float64(count) / length
			entropy -= p * math.Log2(p)
		}
	}

	return entropy
}

// calculateNormalizedEntropy returns entropy normalized to [0, 1] range
// based on the maximum possible entropy for the character set used
func calculateNormalizedEntropy(s string) float64 {
	if len(s) == 0 {
		return 0
	}

	// Determine character set size
	charSetSize := determineCharSetSize(s)
	maxEntropy := math.Log2(float64(charSetSize))
	actualEntropy := calculateEntropy(s)

	// Normalize
	if maxEntropy == 0 {
		return 0
	}
	return actualEntropy / maxEntropy
}

// determineCharSetSize estimates the character set size used in a string
func determineCharSetSize(s string) int {
	hasLower := false
	hasUpper := false
	hasDigit := false
	hasSpecial := false
	hasExtended := false

	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			hasLower = true
		case r >= 'A' && r <= 'Z':
			hasUpper = true
		case r >= '0' && r <= '9':
			hasDigit = true
		case r == '+' || r == '/' || r == '=' || r == '-' || r == '_':
			hasSpecial = true
		case r > 127:
			hasExtended = true
		default:
			hasSpecial = true
		}
	}

	size := 0
	if hasLower {
		size += 26
	}
	if hasUpper {
		size += 26
	}
	if hasDigit {
		size += 10
	}
	if hasSpecial {
		size += 32
	}
	if hasExtended {
		size += 128
	}

	if size == 0 {
		size = 1
	}

	return size
}

// classifyTokenType determines the likely type of token based on content
func classifyTokenType(token string) TokenType {
	lower := strings.ToLower(token)

	// Check for private key indicators
	if strings.Contains(token, "BEGIN PRIVATE KEY") ||
		strings.Contains(token, "BEGIN RSA PRIVATE KEY") ||
		strings.Contains(token, "BEGIN OPENSSH PRIVATE KEY") ||
		strings.Contains(token, "-----BEGIN") {
		return TokenTypePrivateKey
	}

	// Check for connection string patterns
	if strings.Contains(lower, "://") && strings.Contains(token, "@") {
		return TokenTypeConnectionString
	}

	// Check for certificate patterns
	if strings.Contains(token, "BEGIN CERTIFICATE") ||
		strings.Contains(token, "BEGIN PUBLIC KEY") {
		return TokenTypeCertificate
	}

	// Check for common prefixes
	typePrefixes := map[string]TokenType{
		"sk-":         TokenTypeAPIKey,
		"sk_":         TokenTypeSecret,
		"pk_":         TokenTypeAPIKey,
		"ghp_":        TokenTypeToken,
		"gho_":        TokenTypeToken,
		"ghu_":        TokenTypeToken,
		"ghs_":        TokenTypeToken,
		"xoxb-":       TokenTypeToken,
		"xoxp-":       TokenTypeToken,
		"xoxa-":       TokenTypeToken,
		"bearer ":     TokenTypeToken,
		"basic ":      TokenTypePassword,
		"akiai":       TokenTypeSecret,
		"sk_live_":    TokenTypeSecret,
		"sk_test_":    TokenTypeSecret,
		"sg.":         TokenTypeAPIKey,
		"hf_":         TokenTypeAPIKey,
		"r8_":         TokenTypeAPIKey,
		"npm_":        TokenTypeAPIKey,
		"pypi-":       TokenTypeAPIKey,
		"lin_api_":    TokenTypeAPIKey,
		"sbp_":        TokenTypeAPIKey,
		"pmak-":       TokenTypeAPIKey,
		"key-":        TokenTypeAPIKey,
	}

	for prefix, tokenType := range typePrefixes {
		if strings.HasPrefix(lower, prefix) || strings.HasPrefix(token, prefix) {
			return tokenType
		}
	}

	// Check for hash patterns (common hash lengths)
	if isLikelyHash(token) {
		return TokenTypeHash
	}

	return TokenTypeHighEntropy
}

// isLikelyHash checks if a string looks like a cryptographic hash
func isLikelyHash(s string) bool {
	// Common hash lengths in hex
	hashLengths := map[int]string{
		32:  "MD5",
		40:  "SHA1",
		56:  "SHA224",
		64:  "SHA256",
		96:  "SHA384",
		128: "SHA512",
	}

	// Check for hex-only strings
	isHex := true
	for _, r := range s {
		if !unicode.IsDigit(r) && !strings.ContainsRune("abcdefABCDEF", r) {
			isHex = false
			break
		}
	}

	if isHex {
		if _, known := hashLengths[len(s)]; known {
			return true
		}
	}

	return false
}

// calculateConfidence calculates confidence score based on entropy and characteristics
func calculateConfidence(result EntropyResult) float64 {
	confidence := 0.0

	// Base confidence from entropy
	if result.Entropy >= 4.5 {
		confidence += 0.4
	} else if result.Entropy >= 4.0 {
		confidence += 0.3
	} else if result.Entropy >= 3.5 {
		confidence += 0.2
	}

	// Adjust based on normalized entropy (per-character randomness)
	normalized := calculateNormalizedEntropy(result.Token)
	confidence += normalized * 0.3

	// Adjust based on token type
	switch result.TokenType {
	case TokenTypePrivateKey:
		confidence += 0.3
	case TokenTypeConnectionString:
		confidence += 0.25
	case TokenTypeSecret:
		confidence += 0.2
	case TokenTypeAPIKey:
		confidence += 0.15
	case TokenTypeToken:
		confidence += 0.1
	}

	// Adjust based on length (longer = more likely to be a real secret)
	length := len(result.Token)
	switch {
	case length >= 50:
		confidence += 0.1
	case length >= 32:
		confidence += 0.05
	}

	// Cap at 0.99 (never 100% certain)
	if confidence > 0.99 {
		confidence = 0.99
	}

	return confidence
}

// AnalyzeToken performs comprehensive entropy analysis on a token
func AnalyzeToken(token string) EntropyResult {
	result := EntropyResult{
		Token:        token,
		Entropy:      calculateEntropy(token),
		TokenType:    classifyTokenType(token),
		CharSetSize:  determineCharSetSize(token),
		IsRandom:     false,
		IsEncoded:    false,
		EncodingType: "",
	}

	// Determine if string looks random (high entropy relative to length)
	maxEntropy := math.Log2(float64(result.CharSetSize))
	if maxEntropy > 0 && result.Entropy/maxEntropy > 0.8 {
		result.IsRandom = true
	}

	// Check for encoding
	if Base64Entropy(token) {
		result.IsEncoded = true
		result.EncodingType = "base64"
	} else if HexEntropy(token) {
		result.IsEncoded = true
		result.EncodingType = "hex"
	}

	result.Confidence = calculateConfidence(result)

	return result
}

// extractTokens pulls out potential secret-like strings from a line
func extractTokens(line string) []string {
	var tokens []string

	// Split on common delimiters
	fields := strings.FieldsFunc(line, func(r rune) bool {
		return r == ' ' || r == '=' || r == ':' || r == '"' || r == '\'' ||
			r == '(' || r == ')' || r == '[' || r == ']' || r == '{' || r == '}' ||
			r == ',' || r == ';' || r == '\t' || r == '\n' || r == '`' ||
			r == '<' || r == '>' || r == '&' || r == '|'
	})

	for _, field := range fields {
		// Only consider strings that look like potential secrets
		if isLikelySecret(field) {
			tokens = append(tokens, field)
		}
	}

	return tokens
}

// isLikelySecret checks if a string has characteristics of a secret
func isLikelySecret(s string) bool {
	// Must be at least 16 characters
	if len(s) < 16 {
		return false
	}

	// Skip common false positives
	if isFalsePositive(s) {
		return false
	}

	// Must be mostly alphanumeric with some special chars
	alphanumCount := 0
	hasUpper := false
	hasLower := false
	hasDigit := false
	hasSpecial := false

	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == '+' || r == '/' || r == '=' || r == '.' {
			alphanumCount++
		}
		if unicode.IsUpper(r) {
			hasUpper = true
		}
		if unicode.IsLower(r) {
			hasLower = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
		if r == '-' || r == '_' || r == '+' || r == '/' || r == '=' || r == '.' {
			hasSpecial = true
		}
	}

	// At least 80% should be valid secret characters
	if float64(alphanumCount)/float64(len(s)) < 0.8 {
		return false
	}

	// Real secrets typically have mixed case and digits, or special patterns
	mixedComplexity := 0
	if hasUpper {
		mixedComplexity++
	}
	if hasLower {
		mixedComplexity++
	}
	if hasDigit {
		mixedComplexity++
	}
	if hasSpecial {
		mixedComplexity++
	}

	return mixedComplexity >= 2
}

// isFalsePositive checks if a string is likely a false positive
func isFalsePositive(s string) bool {
	lower := strings.ToLower(s)

	// Common false positive patterns
	falsePatterns := []string{
		"example", "placeholder", "your-", "your_", "xxx", "***",
		"changeme", "replace", "insert", "todo", "fixme",
		"null", "none", "undefined", "empty", "nil",
		"test", "mock", "fake", "dummy", "sample",
		"version", "versions", "commit", "commits",
		"uuid", "guid", "hash", "hashes",
		"function", "class", "const", "var", "let",
	}

	for _, pattern := range falsePatterns {
		if strings.Contains(lower, pattern) {
			return true
		}
	}

	// Check for variable names that look like secrets but aren't
	varNamePatterns := []string{
		`^[a-z_][a-z0-9_]*$`, // snake_case variable
	}
	for _, pattern := range varNamePatterns {
		if matched, _ := regexp.MatchString(pattern, s); matched {
			return true
		}
	}

	return false
}

// Base64Entropy returns true if string looks like base64 with high entropy
func Base64Entropy(s string) bool {
	// Must be reasonable length
	if len(s) < 20 {
		return false
	}

	// Base64 characters
	base64Chars := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/="

	base64Count := 0
	for _, r := range s {
		if strings.ContainsRune(base64Chars, r) {
			base64Count++
		}
	}

	// If mostly base64 characters and high entropy, likely a secret
	if float64(base64Count)/float64(len(s)) > 0.95 && calculateEntropy(s) > 4.0 {
		// Additional check: must be multiple of 4 or have padding
		if len(s)%4 == 0 || strings.HasSuffix(s, "=") || strings.HasSuffix(s, "==") {
			return true
		}
	}

	return false
}

// HexEntropy returns true if string looks like hex with high entropy
func HexEntropy(s string) bool {
	// Must be reasonable length
	if len(s) < 32 {
		return false
	}

	// Must be even length for valid hex
	if len(s)%2 != 0 {
		return false
	}

	hexChars := "0123456789abcdefABCDEF"

	hexCount := 0
	for _, r := range s {
		if strings.ContainsRune(hexChars, r) {
			hexCount++
		}
	}

	// If all hex characters and high entropy, likely a secret
	if float64(hexCount)/float64(len(s)) == 1.0 && calculateEntropy(s) > 3.5 {
		return true
	}

	return false
}

// GetEntropyThreshold returns the minimum entropy threshold for a token type
func GetEntropyThreshold(tokenType TokenType) float64 {
	switch tokenType {
	case TokenTypePrivateKey:
		return 3.0
	case TokenTypeConnectionString:
		return 3.5
	case TokenTypeSecret:
		return 4.0
	case TokenTypeAPIKey:
		return 4.0
	case TokenTypeToken:
		return 4.2
	case TokenTypePassword:
		return 3.5
	default:
		return 4.5
	}
}

// FindHighEntropyTokens finds all high-entropy tokens in a string
func FindHighEntropyTokens(content string, minEntropy float64) []EntropyResult {
	var results []EntropyResult

	tokens := extractTokens(content)
	for _, token := range tokens {
		analysis := AnalyzeToken(token)
		if analysis.Entropy >= minEntropy && analysis.Confidence > 0.6 {
			results = append(results, analysis)
		}
	}

	return results
}

// EntropyFinding represents a finding from entropy analysis
type EntropyFinding struct {
	Finding
	EntropyResult
}

// checkHighEntropy checks for high-entropy strings in a line (legacy compatibility)
func checkHighEntropy(file string, line int, content string) *Finding {
	// Extract potential tokens
	tokens := extractTokens(content)

	for _, token := range tokens {
		analysis := AnalyzeToken(token)

		// Check against type-specific threshold
		threshold := GetEntropyThreshold(analysis.TokenType)

		if analysis.Entropy >= threshold && analysis.Confidence > 0.5 {
			// High entropy string that looks like a secret
			return &Finding{
				File:        file,
				Line:        line,
				Pattern:     "High Entropy " + analysis.TokenType.String(),
				Match:       redact(token),
				Description: fmt.Sprintf("High-entropy %s detected (confidence: %.0f%%)", analysis.TokenType.String(), analysis.Confidence*100),
			}
		}
	}

	return nil
}
