package scanner

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"regexp"
	"strings"
	"time"
	"unicode"
)

// ValidationResult represents the outcome of a validation check
type ValidationResult struct {
	Valid      bool
	Confidence float64 // 0.0 - 1.0
	Message    string
}

// Validator defines the interface for secret validators
type Validator interface {
	Validate(match string) ValidationResult
}

// LuhnValidator validates credit card numbers using the Luhn algorithm
type LuhnValidator struct{}

func (v LuhnValidator) Validate(match string) ValidationResult {
	// Extract only digits
	digits := extractDigits(match)
	
	// Credit cards are typically 13-19 digits
	if len(digits) < 13 || len(digits) > 19 {
		return ValidationResult{Valid: false, Confidence: 0.0, Message: "Invalid length for credit card"}
	}

	if !luhnCheck(digits) {
		return ValidationResult{Valid: false, Confidence: 0.0, Message: "Failed Luhn checksum"}
	}

	// Determine card type for additional confidence
	cardType := detectCardType(digits)
	confidence := 0.95
	if cardType != "Unknown" {
		confidence = 0.98
	}

	return ValidationResult{
		Valid:      true,
		Confidence: confidence,
		Message:    "Valid " + cardType + " card number",
	}
}

// luhnCheck implements the Luhn algorithm
func luhnCheck(digits string) bool {
	sum := 0
	alternate := false

	for i := len(digits) - 1; i >= 0; i-- {
		digit := int(digits[i] - '0')
		if alternate {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		alternate = !alternate
	}

	return sum%10 == 0
}

// extractDigits extracts only digit characters from a string
func extractDigits(s string) string {
	var result strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// detectCardType identifies the credit card type based on prefix
func detectCardType(digits string) string {
	switch {
	case strings.HasPrefix(digits, "34") || strings.HasPrefix(digits, "37"):
		return "American Express"
	case strings.HasPrefix(digits, "4"):
		return "Visa"
	case strings.HasPrefix(digits, "51") || strings.HasPrefix(digits, "52") ||
		strings.HasPrefix(digits, "53") || strings.HasPrefix(digits, "54") ||
		strings.HasPrefix(digits, "55") ||
		(strings.HasPrefix(digits, "2221") && len(digits) >= 4 && digits[:4] >= "2221" && digits[:4] <= "2720"):
		return "Mastercard"
	case strings.HasPrefix(digits, "6011") || strings.HasPrefix(digits, "65") ||
		strings.HasPrefix(digits, "644") || strings.HasPrefix(digits, "645") ||
		strings.HasPrefix(digits, "646") || strings.HasPrefix(digits, "647") ||
		strings.HasPrefix(digits, "648") || strings.HasPrefix(digits, "649"):
		return "Discover"
	case strings.HasPrefix(digits, "35"):
		return "JCB"
	case strings.HasPrefix(digits, "36") || strings.HasPrefix(digits, "38"):
		return "Diners Club"
	default:
		return "Unknown"
	}
}

// JWTValidator validates JWT token structure
type JWTValidator struct{}

// JWTHeader represents the header portion of a JWT
type JWTHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

func (v JWTValidator) Validate(match string) ValidationResult {
	parts := strings.Split(match, ".")
	if len(parts) != 3 {
		return ValidationResult{Valid: false, Confidence: 0.0, Message: "Invalid JWT format (expected 3 parts)"}
	}

	// Validate header
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return ValidationResult{Valid: false, Confidence: 0.0, Message: "Invalid JWT header encoding"}
	}

	var header JWTHeader
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return ValidationResult{Valid: false, Confidence: 0.0, Message: "Invalid JWT header JSON"}
	}

	// Validate algorithm
	validAlgs := []string{"HS256", "HS384", "HS512", "RS256", "RS384", "RS512", 
		"ES256", "ES384", "ES512", "PS256", "PS384", "PS512", "EdDSA", "none"}
	validAlg := false
	for _, alg := range validAlgs {
		if header.Alg == alg {
			validAlg = true
			break
		}
	}
	if !validAlg {
		return ValidationResult{Valid: false, Confidence: 0.0, Message: "Invalid JWT algorithm"}
	}

	// Validate payload
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ValidationResult{Valid: false, Confidence: 0.0, Message: "Invalid JWT payload encoding"}
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return ValidationResult{Valid: false, Confidence: 0.0, Message: "Invalid JWT payload JSON"}
	}

	// Check for standard JWT claims (optional but increases confidence)
	confidence := 0.85
	if _, hasExp := payload["exp"]; hasExp {
		confidence += 0.05
	}
	if _, hasIss := payload["iss"]; hasIss {
		confidence += 0.05
	}
	if _, hasSub := payload["sub"]; hasSub {
		confidence += 0.05
	}

	// Check signature length
	sigBytes, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(sigBytes) == 0 {
		return ValidationResult{Valid: false, Confidence: 0.0, Message: "Invalid JWT signature"}
	}

	// Cap confidence at 0.98
	if confidence > 0.98 {
		confidence = 0.98
	}

	return ValidationResult{
		Valid:      true,
		Confidence: confidence,
		Message:    "Valid JWT token (alg: " + header.Alg + ")",
	}
}

// IsJWTExpired checks if a JWT token is expired
func IsJWTExpired(token string) (bool, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false, ErrInvalidToken
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false, err
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return false, err
	}

	exp, ok := payload["exp"].(float64)
	if !ok {
		return false, nil // No expiration
	}

	return time.Now().Unix() > int64(exp), nil
}

// AWSKeyValidator validates AWS Access Key IDs
type AWSKeyValidator struct{}

func (v AWSKeyValidator) Validate(match string) ValidationResult {
	// AWS Access Key ID format: AKIA[0-9A-Z]{16}
	// Extract just the key ID portion
	re := regexp.MustCompile(`AKIA[0-9A-Z]{16}`)
	keyID := re.FindString(match)
	if keyID == "" {
		return ValidationResult{Valid: false, Confidence: 0.0, Message: "Invalid AWS key format"}
	}

	// Validate prefix (AKIA = AWS IAM Access Key)
	validPrefixes := []string{"AKIA", "ASIA", "AROA", "AIDA", "AGPA", "AOTA", "ANPA", "ANVA", "APKA"}
	prefix := keyID[:4]
	
	validPrefix := false
	for _, p := range validPrefixes {
		if prefix == p {
			validPrefix = true
			break
		}
	}

	if !validPrefix {
		return ValidationResult{Valid: false, Confidence: 0.0, Message: "Invalid AWS key prefix"}
	}

	// Check for alphanumeric characters only after prefix
	for _, r := range keyID[4:] {
		if !unicode.IsUpper(r) && !unicode.IsDigit(r) {
			return ValidationResult{Valid: false, Confidence: 0.0, Message: "Invalid characters in AWS key"}
		}
	}

	return ValidationResult{
		Valid:      true,
		Confidence: 0.95,
		Message:    "Valid AWS Access Key ID (" + prefix + ")",
	}
}

// GitHubTokenValidator validates GitHub token formats
type GitHubTokenValidator struct{}

func (v GitHubTokenValidator) Validate(match string) ValidationResult {
	// GitHub token patterns
	patterns := []struct {
		prefix      string
		description string
		minLength   int
		confidence  float64
	}{
		{"ghp_", "Personal Access Token", 36, 0.98},
		{"gho_", "OAuth Access Token", 36, 0.98},
		{"ghu_", "User-to-Server Token", 36, 0.98},
		{"ghs_", "Server-to-Server Token", 36, 0.98},
		{"ghr_", "Refresh Token", 36, 0.98},
		{"github_pat_", "Fine-grained PAT", 81, 0.99},
	}

	for _, p := range patterns {
		if strings.HasPrefix(match, p.prefix) {
			remainder := match[len(p.prefix):]
			if len(remainder) < p.minLength {
				return ValidationResult{Valid: false, Confidence: 0.0, Message: "Token too short for " + p.description}
			}

			// Validate characters (base62)
			for _, r := range remainder {
				if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
					return ValidationResult{Valid: false, Confidence: 0.0, Message: "Invalid characters in " + p.description}
				}
			}

			return ValidationResult{
				Valid:      true,
				Confidence: p.confidence,
				Message:    "Valid GitHub " + p.description,
			}
		}
	}

	return ValidationResult{Valid: false, Confidence: 0.0, Message: "Unknown GitHub token format"}
}

// SlackTokenValidator validates Slack token formats
type SlackTokenValidator struct{}

func (v SlackTokenValidator) Validate(match string) ValidationResult {
	// Slack token patterns
	if strings.HasPrefix(match, "xoxb-") {
		// Bot token: xoxb-xxxxxxxxxxxx-xxxxxxxxxxxx-xxxxxxxxxxxxxxxxxxxxxxxx
		parts := strings.Split(match, "-")
		if len(parts) != 4 {
			return ValidationResult{Valid: false, Confidence: 0.0, Message: "Invalid Slack bot token format"}
		}
		return ValidationResult{Valid: true, Confidence: 0.95, Message: "Valid Slack Bot Token"}
	}

	if strings.HasPrefix(match, "xoxp-") {
		// User token: xoxp-xxxxxxxxxxxx-xxxxxxxxxxxx-xxxxxxxxxxxx-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
		parts := strings.Split(match, "-")
		if len(parts) != 5 {
			return ValidationResult{Valid: false, Confidence: 0.0, Message: "Invalid Slack user token format"}
		}
		return ValidationResult{Valid: true, Confidence: 0.95, Message: "Valid Slack User Token"}
	}

	if strings.HasPrefix(match, "xoxa-") {
		// App-level token: xoxa-xxxxxxxxxxxx-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
		return ValidationResult{Valid: true, Confidence: 0.95, Message: "Valid Slack App-Level Token"}
	}

	if strings.HasPrefix(match, "xoxr") {
		// Refresh token
		return ValidationResult{Valid: true, Confidence: 0.90, Message: "Valid Slack Refresh Token"}
	}

	return ValidationResult{Valid: false, Confidence: 0.0, Message: "Unknown Slack token format"}
}

// StripeKeyValidator validates Stripe API keys
type StripeKeyValidator struct{}

func (v StripeKeyValidator) Validate(match string) ValidationResult {
	// Stripe key format: sk_live_ or sk_test_ followed by 24+ alphanumeric chars
	if strings.HasPrefix(match, "sk_live_") {
		remainder := match[8:]
		if len(remainder) < 24 {
			return ValidationResult{Valid: false, Confidence: 0.0, Message: "Stripe live key too short"}
		}
		return ValidationResult{Valid: true, Confidence: 0.98, Message: "Valid Stripe LIVE secret key (CRITICAL)"}
	}

	if strings.HasPrefix(match, "sk_test_") {
		remainder := match[8:]
		if len(remainder) < 24 {
			return ValidationResult{Valid: false, Confidence: 0.0, Message: "Stripe test key too short"}
		}
		return ValidationResult{Valid: true, Confidence: 0.85, Message: "Valid Stripe TEST secret key"}
	}

	if strings.HasPrefix(match, "pk_live_") {
		return ValidationResult{Valid: true, Confidence: 0.70, Message: "Valid Stripe LIVE publishable key (less sensitive)"}
	}

	if strings.HasPrefix(match, "pk_test_") {
		return ValidationResult{Valid: true, Confidence: 0.60, Message: "Valid Stripe TEST publishable key"}
	}

	return ValidationResult{Valid: false, Confidence: 0.0, Message: "Unknown Stripe key format"}
}

// GenericValidator provides basic validation for unknown patterns
type GenericValidator struct {
	MinEntropy   float64
	MinLength    int
	MaxLength    int
	AllowedChars string
}

func (v GenericValidator) Validate(match string) ValidationResult {
	// Check length
	if len(match) < v.MinLength {
		return ValidationResult{Valid: false, Confidence: 0.0, Message: "Too short"}
	}
	if v.MaxLength > 0 && len(match) > v.MaxLength {
		return ValidationResult{Valid: false, Confidence: 0.0, Message: "Too long"}
	}

	// Check entropy
	entropy := calculateEntropy(match)
	if entropy < v.MinEntropy {
		return ValidationResult{Valid: false, Confidence: 0.0, Message: "Insufficient entropy"}
	}

	// Check allowed characters
	if v.AllowedChars != "" {
		allowedSet := make(map[rune]bool)
		for _, r := range v.AllowedChars {
			allowedSet[r] = true
		}
		for _, r := range match {
			if !allowedSet[r] {
				return ValidationResult{Valid: false, Confidence: 0.0, Message: "Invalid characters"}
			}
		}
	}

	// Calculate confidence based on entropy and length
	confidence := 0.5 + (entropy / 10.0)
	if confidence > 0.90 {
		confidence = 0.90
	}

	return ValidationResult{
		Valid:      true,
		Confidence: confidence,
		Message:    "Passed generic validation",
	}
}

// ValidatorRegistry holds all available validators
var ValidatorRegistry = map[string]Validator{
	"credit_card": LuhnValidator{},
	"jwt":         JWTValidator{},
	"aws_key":     AWSKeyValidator{},
	"github":      GitHubTokenValidator{},
	"slack":       SlackTokenValidator{},
	"stripe":      StripeKeyValidator{},
}

// ValidateWithPattern validates a match using the appropriate validator
func ValidateWithPattern(patternName string, match string) ValidationResult {
	patternName = strings.ToLower(patternName)

	// Map pattern names to validators
	switch {
	case strings.Contains(patternName, "credit") || strings.Contains(patternName, "card"):
		if validator, ok := ValidatorRegistry["credit_card"]; ok {
			return validator.Validate(match)
		}
	case strings.Contains(patternName, "jwt"):
		if validator, ok := ValidatorRegistry["jwt"]; ok {
			return validator.Validate(match)
		}
	case strings.Contains(patternName, "aws") && strings.Contains(patternName, "key"):
		if validator, ok := ValidatorRegistry["aws_key"]; ok {
			return validator.Validate(match)
		}
	case strings.Contains(patternName, "github"):
		if validator, ok := ValidatorRegistry["github"]; ok {
			return validator.Validate(match)
		}
	case strings.Contains(patternName, "slack"):
		if validator, ok := ValidatorRegistry["slack"]; ok {
			return validator.Validate(match)
		}
	case strings.Contains(patternName, "stripe"):
		if validator, ok := ValidatorRegistry["stripe"]; ok {
			return validator.Validate(match)
		}
	}

	// Use generic validator as fallback
	generic := GenericValidator{
		MinEntropy: 3.5,
		MinLength:  16,
		MaxLength:  256,
	}
	return generic.Validate(match)
}

// TimingSafeCompare performs a constant-time string comparison
func TimingSafeCompare(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	result := 0
	for i := 0; i < len(a); i++ {
		result |= int(a[i] ^ b[i])
	}
	return result == 0
}

// HashMatch computes a SHA-256 hash of the match for deduplication
func HashMatch(match string) string {
	hash := sha256.Sum256([]byte(match))
	return base64.StdEncoding.EncodeToString(hash[:])
}
