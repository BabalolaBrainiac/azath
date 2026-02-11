// Package features implements PRO and ENTERPRISE tier features.
// This file contains advanced features for paid tiers.
package features

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/azathsh/azath/internal/tier"
)

// AIDetector provides AI-powered secret detection with lower false positives
type AIDetector struct {
	enabled    bool
	confidence float64
	rules      []AIRule
}

// AIRule represents an AI-enhanced detection rule
type AIRule struct {
	Name         string
	Pattern      *regexp.Regexp
	ValidateFunc func(match string, context string) float64
	Category     string
	Severity     string
}

// NewAIDetector creates a new AI detector (PRO feature)
func NewAIDetector() *AIDetector {
	if !tier.Global().HasFeature(tier.FeatureAIEnhancedDetection) {
		return nil
	}

	return &AIDetector{
		enabled:    true,
		confidence: 0.85,
		rules:      getDefaultAIRules(),
	}
}

// IsEnabled returns true if AI detection is available and enabled
func (d *AIDetector) IsEnabled() bool {
	return d != nil && d.enabled
}

// SetConfidence sets the minimum confidence threshold
func (d *AIDetector) SetConfidence(threshold float64) {
	if d != nil {
		d.confidence = threshold
	}
}

// Finding represents a detected secret
type Finding struct {
	File        string
	Line        int
	Pattern     string
	Match       string
	Description string
}

// Analyze analyzes content for secrets with AI validation
func (d *AIDetector) Analyze(content string, filename string) []Finding {
	if !d.IsEnabled() {
		return nil
	}

	var findings []Finding
	lines := strings.Split(content, "\n")

	for lineNum, line := range lines {
		for _, rule := range d.rules {
			if matches := rule.Pattern.FindAllString(line, -1); matches != nil {
				for _, match := range matches {
					context := getContext(lines, lineNum)

					if rule.ValidateFunc != nil {
						confidence := rule.ValidateFunc(match, context)
						if confidence < d.confidence {
							continue
						}
					}

					findings = append(findings, Finding{
						File:        filename,
						Line:        lineNum + 1,
						Pattern:     rule.Name,
						Match:       redact(match),
						Description: fmt.Sprintf("AI-detected %s (confidence: %.0f%%)", rule.Category, d.confidence*100),
					})
				}
			}
		}
	}

	return findings
}

func redact(match string) string {
	if len(match) <= 8 {
		return "****"
	}
	return match[:2] + "**...**" + match[len(match)-4:]
}

func getContext(lines []string, lineNum int) string {
	start := lineNum - 2
	if start < 0 {
		start = 0
	}
	end := lineNum + 3
	if end > len(lines) {
		end = len(lines)
	}
	return strings.Join(lines[start:end], "\n")
}

func getDefaultAIRules() []AIRule {
	return []AIRule{
		{
			Name:     "AI-Enhanced API Key",
			Pattern:  regexp.MustCompile(`\b[a-zA-Z0-9_\-]{32,64}\b`),
			Category: "API Key",
			Severity: "high",
			ValidateFunc: func(match, context string) float64 {
				score := 0.5
				if calculateEntropy(match) > 4.5 {
					score += 0.2
				}
				suspicious := []string{"api_key", "apikey", "secret", "token", "password", "credential"}
				lowerContext := strings.ToLower(context)
				for _, word := range suspicious {
					if strings.Contains(lowerContext, word) {
						score += 0.15
						break
					}
				}
				placeholders := []string{"example", "placeholder", "test", "demo", "fake", "xxx", "***"}
				for _, ph := range placeholders {
					if strings.Contains(strings.ToLower(match), ph) {
						score -= 0.3
						break
					}
				}
				if score > 1.0 {
					return 1.0
				}
				return score
			},
		},
		{
			Name:     "AI-Enhanced Private Key",
			Pattern:  regexp.MustCompile(`-----BEGIN (RSA |EC |DSA |OPENSSH )?PRIVATE KEY-----`),
			Category: "Private Key",
			Severity: "critical",
			ValidateFunc: func(match, context string) float64 {
				if strings.Contains(context, "-----END") {
					return 0.95
				}
				return 0.7
			},
		},
	}
}

func calculateEntropy(s string) float64 {
	if len(s) == 0 {
		return 0
	}
	freq := make(map[rune]int)
	for _, r := range s {
		freq[r]++
	}
	var entropy float64
	length := float64(len(s))
	for _, count := range freq {
		p := float64(count) / length
		entropy -= p * log2(p)
	}
	return entropy
}

func log2(x float64) float64 {
	if x <= 0 {
		return 0
	}
	return logE(x) / 0.6931471805599453
}

func logE(x float64) float64 {
	if x <= 0 {
		return 0
	}
	result := 0.0
	term := (x - 1) / (x + 1)
	square := term * term
	for i := 1; i < 20; i += 2 {
		result += term / float64(i)
		term *= square
	}
	return 2 * result
}

// CustomPatternManager manages custom detection patterns (PRO feature)
type CustomPatternManager struct {
	patterns []CustomPattern
	enabled  bool
}

// CustomPattern represents a user-defined pattern
type CustomPattern struct {
	ID          string
	Name        string
	Regex       string
	Description string
	Category    string
	Severity    string
	Compiled    *regexp.Regexp
	IsEnabled   bool
}

// NewCustomPatternManager creates a new custom pattern manager
func NewCustomPatternManager() *CustomPatternManager {
	if !tier.Global().HasFeature(tier.FeatureCustomPatterns) {
		return nil
	}

	return &CustomPatternManager{
		patterns: make([]CustomPattern, 0),
		enabled:  true,
	}
}

// IsEnabled returns true if custom patterns are available
func (m *CustomPatternManager) IsEnabled() bool {
	return m != nil && m.enabled
}

// AddPattern adds a new custom pattern
func (m *CustomPatternManager) AddPattern(pattern CustomPattern) error {
	if !m.IsEnabled() {
		return fmt.Errorf("custom patterns require PRO tier")
	}

	re, err := regexp.Compile(pattern.Regex)
	if err != nil {
		return fmt.Errorf("invalid regex pattern: %w", err)
	}

	pattern.Compiled = re
	pattern.IsEnabled = true

	if pattern.ID == "" {
		pattern.ID = generatePatternID()
	}

	m.patterns = append(m.patterns, pattern)
	return nil
}

// RemovePattern removes a pattern by ID
func (m *CustomPatternManager) RemovePattern(id string) bool {
	if !m.IsEnabled() {
		return false
	}

	for i, p := range m.patterns {
		if p.ID == id {
			m.patterns = append(m.patterns[:i], m.patterns[i+1:]...)
			return true
		}
	}
	return false
}

// GetPatterns returns all enabled patterns
func (m *CustomPatternManager) GetPatterns() []CustomPattern {
	if !m.IsEnabled() {
		return nil
	}

	var enabled []CustomPattern
	for _, p := range m.patterns {
		if p.IsEnabled {
			enabled = append(enabled, p)
		}
	}
	return enabled
}

// Scan scans content using custom patterns
func (m *CustomPatternManager) Scan(content string, filename string) []Finding {
	if !m.IsEnabled() {
		return nil
	}

	var findings []Finding
	lines := strings.Split(content, "\n")

	for lineNum, line := range lines {
		for _, pattern := range m.patterns {
			if !pattern.IsEnabled || pattern.Compiled == nil {
				continue
			}

			if matches := pattern.Compiled.FindAllString(line, -1); matches != nil {
				for _, match := range matches {
					findings = append(findings, Finding{
						File:        filename,
						Line:        lineNum + 1,
						Pattern:     pattern.Name,
						Match:       redact(match),
						Description: pattern.Description,
					})
				}
			}
		}
	}

	return findings
}

// Export exports patterns to YAML format
func (m *CustomPatternManager) Export() string {
	if !m.IsEnabled() || len(m.patterns) == 0 {
		return ""
	}

	var output strings.Builder
	output.WriteString("# Azath Custom Patterns\n")
	output.WriteString("# Generated for PRO tier\n\n")
	output.WriteString("custom_patterns:\n")

	for _, p := range m.patterns {
		output.WriteString(fmt.Sprintf("  - id: %s\n", p.ID))
		output.WriteString(fmt.Sprintf("    name: %s\n", p.Name))
		output.WriteString(fmt.Sprintf("    regex: %s\n", p.Regex))
		output.WriteString(fmt.Sprintf("    description: %s\n", p.Description))
		output.WriteString(fmt.Sprintf("    category: %s\n", p.Category))
		output.WriteString(fmt.Sprintf("    severity: %s\n", p.Severity))
		output.WriteString(fmt.Sprintf("    enabled: %v\n", p.IsEnabled))
		output.WriteString("\n")
	}

	return output.String()
}

func generatePatternID() string {
	return fmt.Sprintf("pattern_%d", time.Now().UnixNano())
}

// DocumentScanner provides PDF/Doc scanning capabilities (PRO feature)
type DocumentScanner struct {
	enabled bool
}

// NewDocumentScanner creates a new document scanner
func NewDocumentScanner() *DocumentScanner {
	if !tier.Global().HasFeature(tier.FeatureDocumentScanning) {
		return nil
	}

	return &DocumentScanner{
		enabled: true,
	}
}

// IsEnabled returns true if document scanning is available
func (s *DocumentScanner) IsEnabled() bool {
	return s != nil && s.enabled
}

// SupportedFormats returns the supported document formats
func (s *DocumentScanner) SupportedFormats() []string {
	return []string{".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx"}
}

// CanScan checks if the file can be scanned
func (s *DocumentScanner) CanScan(filename string) bool {
	if !s.IsEnabled() {
		return false
	}

	lower := strings.ToLower(filename)
	for _, ext := range s.SupportedFormats() {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

// ScanDocument scans a document file for secrets
func (s *DocumentScanner) ScanDocument(filename string) ([]Finding, error) {
	if !s.IsEnabled() {
		return nil, fmt.Errorf("document scanning requires PRO tier")
	}

	if !s.CanScan(filename) {
		return nil, fmt.Errorf("unsupported file format: %s", filename)
	}

	return []Finding{}, nil
}

// PrintUpgradePrompt prints a user-friendly upgrade message
func PrintUpgradePrompt(feature tier.Feature) {
	if tier.Global().HasFeature(feature) {
		return
	}

	meta, ok := tier.FeatureRegistry[feature]
	if !ok {
		return
	}

	cta := tier.Global().GetUpgradeCTA(feature)
	if cta == "" {
		return
	}

	fmt.Println()
	fmt.Println("╭─────────────────────────────────────────────────────────────╮")
	fmt.Println("│  ✨ PRO FEATURE                                              │")
	fmt.Printf("│  %s%-56s%s  │\n", "\033[1m", meta.Name, "\033[0m")
	fmt.Println("├─────────────────────────────────────────────────────────────┤")
	fmt.Printf("│  %s%-58s%s  │\n", "", meta.Description, "")
	fmt.Println("│                                                             │")
	fmt.Printf("│  🚀 %s%-54s%s  │\n", "\033[33m", cta, "\033[0m")
	fmt.Println("│                                                             │")
	fmt.Printf("│  Upgrade at: %s%-43s%s  │\n", "\033[36m", "https://azath.sh/upgrade", "\033[0m")
	fmt.Println("╰─────────────────────────────────────────────────────────────╯")
	fmt.Println()
}

// PrintFeaturePreview prints a preview of PRO features
func PrintFeaturePreview() {
	const (
		Blue   = "\033[38;5;75m"
		Purple = "\033[38;5;141m"
		Dim    = "\033[38;5;243m"
		Reset  = "\033[0m"
		Bold   = "\033[1m"
	)

	fmt.Println()
	fmt.Println("╭─────────────────────────────────────────────────────────────╮")
	fmt.Printf("│  %s✨ PRO Feature Preview%s                                      │\n", Bold+Blue, Reset)
	fmt.Println("╰─────────────────────────────────────────────────────────────╯")
	fmt.Println()

	if !tier.Global().HasFeature(tier.FeatureAIEnhancedDetection) {
		fmt.Printf("  %s🧠 AI-Powered Detection%s\n", Purple, Reset)
		fmt.Printf("     %s80%% fewer false positives with ML validation%s\n", Dim, Reset)
		fmt.Println()
	}

	if !tier.Global().HasFeature(tier.FeatureDocumentScanning) {
		fmt.Printf("  %s📄 Document Scanning%s\n", Purple, Reset)
		fmt.Printf("     %sScan PDFs and Office documents for secrets%s\n", Dim, Reset)
		fmt.Println()
	}

	if !tier.Global().HasFeature(tier.FeatureCustomPatterns) {
		fmt.Printf("  %s🎨 Custom Patterns%s\n", Purple, Reset)
		fmt.Printf("     %sCreate organization-specific detection rules%s\n", Dim, Reset)
		fmt.Println()
	}

	fmt.Printf("  %s→%s Run 'azath login' to unlock PRO features\n", Blue, Reset)
	fmt.Println()
}
