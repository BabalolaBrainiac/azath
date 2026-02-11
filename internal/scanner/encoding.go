package scanner

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

// EncodedSecretDetector handles detection of secrets in various encodings
type EncodedSecretDetector struct {
	// Maximum decoded content size to scan (safety limit)
	MaxDecodedSize int
	// Minimum length for encoded strings to analyze
	MinEncodedLength int
	// Enable recursive decoding (detect double-encoded secrets)
	EnableRecursive bool
	// Max recursion depth
	MaxRecursionDepth int
}

// NewEncodedSecretDetector creates a detector with default settings
func NewEncodedSecretDetector() *EncodedSecretDetector {
	return &EncodedSecretDetector{
		MaxDecodedSize:    1024 * 1024, // 1MB
		MinEncodedLength:  20,
		EnableRecursive:   true,
		MaxRecursionDepth: 3,
	}
}

// EncodedFinding represents a finding in encoded content
type EncodedFinding struct {
	Finding
	EncodingType     string
	OriginalEncoded  string
	RecursionLevel   int
}

// DetectionResult contains all findings from encoded content scanning
type DetectionResult struct {
	Findings        []EncodedFinding
	DecodedBytes    int
	EncodingChain   []string
}

// DetectAndDecode scans content for encoded secrets and decodes them
func (d *EncodedSecretDetector) DetectAndDecode(content []byte) DetectionResult {
	result := DetectionResult{
		Findings:      make([]EncodedFinding, 0),
		EncodingChain: make([]string, 0),
	}

	// Scan for base64-encoded secrets
	base64Findings := d.scanBase64(content, 0)
	result.Findings = append(result.Findings, base64Findings...)

	// Scan for hex-encoded secrets
	hexFindings := d.scanHex(content, 0)
	result.Findings = append(result.Findings, hexFindings...)

	// Scan for URL-encoded secrets
	urlFindings := d.scanURLEncoded(content, 0)
	result.Findings = append(result.Findings, urlFindings...)

	return result
}

// DetectAndDecodeString is a convenience wrapper for string content
func (d *EncodedSecretDetector) DetectAndDecodeString(content string) DetectionResult {
	return d.DetectAndDecode([]byte(content))
}

// base64Regex matches potential base64-encoded strings
var base64Regex = regexp.MustCompile(`(?:[A-Za-z0-9+/]{4}){4,}(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?`)

// scanBase64 scans for base64-encoded secrets
func (d *EncodedSecretDetector) scanBase64(content []byte, recursionLevel int) []EncodedFinding {
	var findings []EncodedFinding

	if recursionLevel > d.MaxRecursionDepth {
		return findings
	}

	matches := base64Regex.FindAllIndex(content, -1)
	for _, match := range matches {
		encoded := string(content[match[0]:match[1]])

		// Skip if too short
		if len(encoded) < d.MinEncodedLength {
			continue
		}

		// Check if it looks like a base64 secret (high entropy)
		if !looksLikeBase64Secret(encoded) {
			continue
		}

		// Decode
		decoded, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			// Try URL-safe base64
			decoded, err = base64.URLEncoding.DecodeString(encoded)
			if err != nil {
				continue
			}
		}

		// Skip if decoded content is too large
		if len(decoded) > d.MaxDecodedSize {
			continue
		}

		// Scan decoded content for secrets
		decodedStr := string(decoded)
		lineNum := bytes.Count(content[:match[0]], []byte{'\n'}) + 1

		// Check for known secret patterns in decoded content
		for _, pattern := range DefaultPatterns {
			if pattern.Regex.MatchString(decodedStr) {
				findings = append(findings, EncodedFinding{
					Finding: Finding{
						File:        "",
						Line:        lineNum,
						Pattern:     pattern.Name + " (Base64 Encoded)",
						Match:       redact(pattern.Regex.FindString(decodedStr)),
						Description: pattern.Description + " (found in base64-encoded content)",
					},
					EncodingType:   "base64",
					OriginalEncoded: encoded[:min(20, len(encoded))] + "...",
					RecursionLevel: recursionLevel,
				})
			}
		}

		// Check for high entropy in decoded content
		tokens := extractTokens(decodedStr)
		for _, token := range tokens {
			if len(token) >= 20 && calculateEntropy(token) > 4.5 {
				findings = append(findings, EncodedFinding{
					Finding: Finding{
						File:        "",
						Line:        lineNum,
						Pattern:     "High Entropy String (Base64 Encoded)",
						Match:       redact(token),
						Description: "High-entropy string found in base64-encoded content",
					},
					EncodingType:   "base64",
					OriginalEncoded: encoded[:min(20, len(encoded))] + "...",
					RecursionLevel: recursionLevel,
				})
			}
		}

		// Check for nested encoding
		if d.EnableRecursive && recursionLevel < d.MaxRecursionDepth {
			nestedFindings := d.scanBase64(decoded, recursionLevel+1)
			for i := range nestedFindings {
				nestedFindings[i].RecursionLevel = recursionLevel + 1
				nestedFindings[i].EncodingType = "base64(base64)"
			}
			findings = append(findings, nestedFindings...)
		}
	}

	return findings
}

// hexRegex matches potential hex-encoded strings (at least 32 hex chars)
var hexRegex = regexp.MustCompile(`(?:[a-fA-F0-9]{2}){16,}`)

// scanHex scans for hex-encoded secrets
func (d *EncodedSecretDetector) scanHex(content []byte, recursionLevel int) []EncodedFinding {
	var findings []EncodedFinding

	if recursionLevel > d.MaxRecursionDepth {
		return findings
	}

	matches := hexRegex.FindAllIndex(content, -1)
	for _, match := range matches {
		encoded := string(content[match[0]:match[1]])

		// Skip if too short
		if len(encoded) < d.MinEncodedLength {
			continue
		}

		// Check if it looks like a hex secret (not just a UUID or hash)
		if !looksLikeHexSecret(encoded) {
			continue
		}

		// Decode
		decoded, err := hex.DecodeString(encoded)
		if err != nil {
			continue
		}

		// Skip if decoded content is too large
		if len(decoded) > d.MaxDecodedSize {
			continue
		}

		// Scan decoded content
		decodedStr := string(decoded)
		lineNum := bytes.Count(content[:match[0]], []byte{'\n'}) + 1

		// Check for private key patterns
		if looksLikePrivateKey(decodedStr) {
			findings = append(findings, EncodedFinding{
				Finding: Finding{
					File:        "",
					Line:        lineNum,
					Pattern:     "Private Key (Hex Encoded)",
					Match:       redact(decodedStr[:min(50, len(decodedStr))]),
					Description: "Private key found in hex-encoded content",
				},
				EncodingType:   "hex",
				OriginalEncoded: encoded[:min(30, len(encoded))] + "...",
				RecursionLevel: recursionLevel,
			})
		}

		// Check for secret patterns
		for _, pattern := range DefaultPatterns {
			if pattern.Regex.MatchString(decodedStr) {
				findings = append(findings, EncodedFinding{
					Finding: Finding{
						File:        "",
						Line:        lineNum,
						Pattern:     pattern.Name + " (Hex Encoded)",
						Match:       redact(pattern.Regex.FindString(decodedStr)),
						Description: pattern.Description + " (found in hex-encoded content)",
					},
					EncodingType:   "hex",
					OriginalEncoded: encoded[:min(30, len(encoded))] + "...",
					RecursionLevel: recursionLevel,
				})
			}
		}
	}

	return findings
}

// urlEncodedRegex matches URL-encoded strings that might contain secrets
var urlEncodedRegex = regexp.MustCompile(`(?:%[0-9A-Fa-f]{2}){8,}`)

// scanURLEncoded scans for URL-encoded secrets
func (d *EncodedSecretDetector) scanURLEncoded(content []byte, recursionLevel int) []EncodedFinding {
	var findings []EncodedFinding

	if recursionLevel > d.MaxRecursionDepth {
		return findings
	}

	// First, look for URL-encoded content within query strings
	// Pattern: key=value where value is URL-encoded
	urlSecretRegex := regexp.MustCompile(`(?i)(?:password|secret|token|key|credential)s?=[^&\s]{8,}`)

	matches := urlEncodedRegex.FindAllIndex(content, -1)
	for _, match := range matches {
		encoded := string(content[match[0]:match[1]])

		// Skip if too short
		if len(encoded) < d.MinEncodedLength {
			continue
		}

		// Decode
		decoded, err := url.QueryUnescape(encoded)
		if err != nil {
			continue
		}

		// Skip if decoded content is too large
		if len(decoded) > d.MaxDecodedSize {
			continue
		}

		lineNum := bytes.Count(content[:match[0]], []byte{'\n'}) + 1

		// Check if decoded content looks like a secret
		if isLikelySecret(decoded) {
			findings = append(findings, EncodedFinding{
				Finding: Finding{
					File:        "",
					Line:        lineNum,
					Pattern:     "URL-Encoded Secret",
					Match:       redact(decoded),
					Description: "Secret value found in URL-encoded content",
				},
				EncodingType:   "url",
				OriginalEncoded: encoded[:min(30, len(encoded))],
				RecursionLevel: recursionLevel,
			})
		}
	}

	// Also check for embedded credentials in URLs
	urlMatches := urlSecretRegex.FindAllIndex(content, -1)
	for _, match := range urlMatches {
		encoded := string(content[match[0]:match[1]])
		lineNum := bytes.Count(content[:match[0]], []byte{'\n'}) + 1

		parts := strings.SplitN(encoded, "=", 2)
		if len(parts) == 2 {
			key := parts[0]
			value := parts[1]

			// Check if value is URL-encoded
			if decoded, err := url.QueryUnescape(value); err == nil && decoded != value {
				findings = append(findings, EncodedFinding{
					Finding: Finding{
						File:        "",
						Line:        lineNum,
						Pattern:     "URL-Encoded " + key,
						Match:       redact(decoded),
						Description: "URL-encoded " + key + " detected",
					},
					EncodingType:   "url",
					OriginalEncoded: value[:min(30, len(value))],
					RecursionLevel: recursionLevel,
				})
			}
		}
	}

	return findings
}

// looksLikeBase64Secret determines if a base64 string is likely a secret
func looksLikeBase64Secret(s string) bool {
	// Must be a multiple of 4 (base64 padding)
	if len(s)%4 != 0 && !strings.HasSuffix(s, "=") && !strings.HasSuffix(s, "==") {
		return false
	}

	// Check entropy - encoded secrets should have high entropy
	entropy := calculateEntropy(s)
	if entropy < 3.5 {
		return false
	}

	// Check for padding patterns that indicate real base64
	if !strings.Contains(s, "=") && len(s)%4 != 0 {
		return false
	}

	return true
}

// looksLikeHexSecret determines if a hex string is likely a secret
func looksLikeHexSecret(s string) bool {
	// Must be even length for valid hex
	if len(s)%2 != 0 {
		return false
	}

	// Check entropy
	entropy := calculateEntropy(s)
	if entropy < 3.0 {
		return false
	}

	// Skip common non-secret hex patterns
	// UUIDs: 8-4-4-4-12 pattern
	uuidPattern := regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	if uuidPattern.MatchString(s) {
		return false
	}

	// Simple hashes (exactly 32, 40, 64, 128 chars without dashes)
	simpleHashPattern := regexp.MustCompile(`^[0-9a-fA-F]{32}$|^[0-9a-fA-F]{40}$|^[0-9a-fA-F]{64}$|^[0-9a-fA-F]{128}$`)
	if simpleHashPattern.MatchString(s) {
		// Could be a hash, but could also be a key - check for context clues
		return false
	}

	return true
}

// looksLikePrivateKey checks if content looks like a private key
func looksLikePrivateKey(s string) bool {
	// Check for PEM headers
	if strings.Contains(s, "BEGIN PRIVATE KEY") ||
		strings.Contains(s, "BEGIN RSA PRIVATE KEY") ||
		strings.Contains(s, "BEGIN EC PRIVATE KEY") ||
		strings.Contains(s, "BEGIN OPENSSH PRIVATE KEY") ||
		strings.Contains(s, "BEGIN DSA PRIVATE KEY") {
		return true
	}

	// Check for binary private key markers
	if strings.Contains(s, "ssh-rsa") || strings.Contains(s, "ssh-ed25519") || strings.Contains(s, "ssh-dss") {
		return true
	}

	return false
}

// isBase64Like checks if a string consists of mostly base64 characters
func isBase64Like(s string) bool {
	base64Chars := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/="
	validCount := 0
	for _, r := range s {
		if strings.ContainsRune(base64Chars, r) {
			validCount++
		}
	}
	return float64(validCount)/float64(len(s)) > 0.95
}

// isHexLike checks if a string consists of only hex characters
func isHexLike(s string) bool {
	for _, r := range s {
		if !unicode.IsDigit(r) && !strings.ContainsRune("abcdefABCDEF", r) {
			return false
		}
	}
	return true
}

// ScanFileForEncodedSecrets scans a file for encoded secrets
func (d *EncodedSecretDetector) ScanFileForEncodedSecrets(filepath string, content []byte) []EncodedFinding {
	findings := d.DetectAndDecode(content).Findings

	// Update file paths
	for i := range findings {
		findings[i].File = filepath
	}

	return findings
}

// StreamingEncodedScan scans content line by line for encoded secrets
func (d *EncodedSecretDetector) StreamingEncodedScan(filepath string, content []byte, callback func(EncodedFinding)) {
	scanner := bufio.NewScanner(bytes.NewReader(content))
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// Quick check for potential encoded content
		if !hasPotentialEncoding(line) {
			continue
		}

		// Scan this line
		result := d.DetectAndDecodeString(line)
		for _, finding := range result.Findings {
			finding.File = filepath
			finding.Line = lineNum
			callback(finding)
		}
	}
}

// hasPotentialEncoding quickly checks if a line might contain encoded content
func hasPotentialEncoding(line string) bool {
	// Check for base64 indicators
	if strings.Contains(line, "==") || strings.Contains(line, "=") {
		return true
	}

	// Check for URL encoding
	if strings.Contains(line, "%") {
		return true
	}

	// Check for long alphanumeric strings (potential hex or base64)
	longAlphaNum := regexp.MustCompile(`[a-fA-F0-9]{32,}|[A-Za-z0-9+/]{40,}`)
	if longAlphaNum.MatchString(line) {
		return true
	}

	return false
}

// DecodeIfPossible attempts to decode a string if it's encoded
func DecodeIfPossible(s string) (string, string, bool) {
	// Try base64
	if decoded, err := base64.StdEncoding.DecodeString(s); err == nil {
		return string(decoded), "base64", true
	}
	if decoded, err := base64.URLEncoding.DecodeString(s); err == nil {
		return string(decoded), "base64url", true
	}

	// Try hex
	if decoded, err := hex.DecodeString(s); err == nil {
		return string(decoded), "hex", true
	}

	// Try URL decoding
	if decoded, err := url.QueryUnescape(s); err == nil && decoded != s {
		return decoded, "url", true
	}

	return s, "", false
}
