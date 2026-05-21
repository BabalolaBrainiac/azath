package scanner

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// Finding represents a detected secret in a file
type Finding struct {
	ID          string
	File        string
	Line        int
	Pattern     string
	Match       string
	Description string
}

// ScanFiles scans multiple files for secrets concurrently
func ScanFiles(files []string) []Finding {
	var findings []Finding
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, file := range files {
		wg.Add(1)
		go func(f string) {
			defer wg.Done()
			fileFindings := scanFile(f)
			if len(fileFindings) > 0 {
				mu.Lock()
				findings = append(findings, fileFindings...)
				mu.Unlock()
			}
		}(file)
	}

	wg.Wait()
	return findings
}

func scanFile(filepath string) []Finding {
	var findings []Finding

	// Skip files that shouldn't be scanned
	if shouldSkip(filepath) {
		return findings
	}

	file, err := os.Open(filepath)
	if err != nil {
		return findings
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// Skip comments and likely false positives
		if isLikelyFalsePositive(line) {
			continue
		}

		// Skip lines that are just referencing env vars (not exposing secrets)
		if isEnvVarReference(line) {
			continue
		}

		// Check against all patterns
		for _, pattern := range DefaultPatterns {
			if pattern.Regex.MatchString(line) {
				match := pattern.Regex.FindString(line)
				findings = append(findings, Finding{
					File:        filepath,
					Line:        lineNum,
					Pattern:     pattern.Name,
					Match:       redact(match),
					Description: pattern.Description,
				})
			}
		}

		// Check for high-entropy strings
		if finding := checkHighEntropy(filepath, lineNum, line); finding != nil {
			findings = append(findings, *finding)
		}
	}

	return findings
}


func shouldSkip(path string) bool {
	// Skip binary and media files
	skipExtensions := []string{
		".jpg", ".jpeg", ".png", ".gif", ".bmp", ".ico", ".webp", ".svg",
		".mp3", ".mp4", ".wav", ".avi", ".mov", ".mkv",
		".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx",
		".zip", ".tar", ".gz", ".rar", ".7z",
		".exe", ".dll", ".so", ".dylib", ".bin",
		".woff", ".woff2", ".ttf", ".eot", ".otf",
		".min.js", ".min.css", ".map",
	}

	// Skip common non-source directories
	skipPaths := []string{
		"node_modules/", ".git/", "vendor/", ".venv/", "venv/",
		"__pycache__/", ".cache/", "dist/", "build/",
		".next/", ".nuxt/", "coverage/", ".nyc_output/",
	}

	for _, ext := range skipExtensions {
		if strings.HasSuffix(strings.ToLower(path), ext) {
			return true
		}
	}

	for _, skipPath := range skipPaths {
		if strings.Contains(path, skipPath) {
			return true
		}
	}

	// Skip lock files
	base := filepath.Base(path)
	lockFiles := []string{"package-lock.json", "yarn.lock", "pnpm-lock.yaml", "go.sum", "Cargo.lock", "Gemfile.lock", "poetry.lock"}
	for _, lockFile := range lockFiles {
		if base == lockFile {
			return true
		}
	}

	return false
}

// isEnvFile checks if the file is a .env file (which is designed to hold secrets)
func isEnvFile(path string) bool {
	base := filepath.Base(path)
	return strings.HasPrefix(base, ".env") || base == ".env"
}

func isLikelyFalsePositive(line string) bool {
	trimmed := strings.TrimSpace(line)

	// Skip empty lines
	if trimmed == "" {
		return true
	}

	// Skip comments
	commentPrefixes := []string{"//", "#", "/*", "*", "<!--", "--", "rem ", "::"}
	for _, prefix := range commentPrefixes {
		if strings.HasPrefix(strings.ToLower(trimmed), prefix) {
			return true
		}
	}

	// Skip placeholder/example patterns
	placeholders := []string{
		"example", "placeholder", "your-api-key", "your_api_key",
		"xxx", "***", "...", "insert", "<your", "${", "{{",
		"test", "demo", "sample", "dummy", "fake", "mock",
		"todo", "fixme", "changeme", "replace",
	}

	lower := strings.ToLower(trimmed)
	for _, ph := range placeholders {
		if strings.Contains(lower, ph) {
			return true
		}
	}

	return false
}

// isEnvVarReference checks if the line is just referencing an env var, not exposing a secret
func isEnvVarReference(line string) bool {
	lower := strings.ToLower(line)

	// Common patterns for environment variable lookups (SAFE - not exposing secrets)
	envVarPatterns := []string{
		// JavaScript/TypeScript
		"process.env.",
		"process.env[",
		"getenv(",
		"getenvvar(",
		"env.", // e.g., env.API_KEY
		"env[",
		// Python
		"os.getenv(",
		"os.environ[",
		"os.environ.get(",
		// Go
		"os.getenv(",
		"os.lookupenv(",
		// Ruby
		"env[",
		"env.fetch(",
		// PHP
		"getenv(",
		"$_env[",
		"$_server[",
		// Java
		"system.getenv(",
		"environment.getproperty(",
		// .NET
		"environment.getenvironmentvariable(",
		"configuration[",
		// Generic
		"new resend(",  // SDK initialization with a variable
		"resend(",
		"client(",
		"sdk(",
	}

	for _, pattern := range envVarPatterns {
		if strings.Contains(lower, pattern) {
			return true
		}
	}

	// Check if this is just using a variable (not a hardcoded string)
	// e.g., `const result = someFunction(apiKey)` is safe
	// but `const result = someFunction("sk-actual-key")` is not

	// If line contains quotes with a long string inside, it might be a hardcoded secret
	// But if it doesn't have quotes with long values, it's just a variable reference
	hasHardcodedString := regexp.MustCompile(`['"][a-zA-Z0-9\-_]{20,}['"]`).MatchString(line)

	// If no hardcoded string and matches common SDK/function patterns, skip it
	if !hasHardcodedString {
		sdkPatterns := []string{
			".send(",
			".emails.",
			".create(",
			".post(",
			".get(",
			".render",
			"await ",
			"return ",
			"from ",
			"import ",
		}
		for _, p := range sdkPatterns {
			if strings.Contains(lower, p) {
				return true
			}
		}
	}

	return false
}

func redact(match string) string {
	if len(match) <= 8 {
		return "****"
	}
	// Show first 2 and last 4 characters for better security
	return match[:2] + "**...**" + match[len(match)-4:]
}

// PrintFindings displays detected secrets in a formatted way
func PrintFindings(findings []Finding) {
	fmt.Println("[!] \033[1;31mSecrets Detected:\033[0m")
	fmt.Println(strings.Repeat("─", 60))

	for i, f := range findings {
		fmt.Printf("\n  \033[1;33m[%d]\033[0m %s\n", i+1, f.Pattern)
		fmt.Printf("      \033[90mFile:\033[0m    %s:%d\n", f.File, f.Line)
		fmt.Printf("      \033[90mMatch:\033[0m   %s\n", f.Match)
		fmt.Printf("      \033[90mInfo:\033[0m    %s\n", f.Description)
	}

	fmt.Println()
	fmt.Println(strings.Repeat("─", 60))
	fmt.Printf("  \033[1mTotal:\033[0m %d secret(s) found\n", len(findings))
}

// deduplicateFindings removes duplicate findings
func deduplicateFindings(findings []Finding) []Finding {
	seen := make(map[string]bool)
	var result []Finding

	for _, f := range findings {
		key := fmt.Sprintf("%s:%d:%s", f.File, f.Line, f.Pattern)
		if !seen[key] {
			seen[key] = true
			result = append(result, f)
		}
	}

	return result
}

// PrintFindingsGrouped displays findings with elegant, modern CLI design
func PrintFindingsGrouped(findings []Finding) {
	if len(findings) == 0 {
		return
	}

	// Modern color palette
	const (
		// Primary colors
		Purple     = "\033[38;5;141m" // Soft purple for branding
		PurpleBold = "\033[1;38;5;141m"
		Red        = "\033[38;5;203m" // Soft red for critical
		Orange     = "\033[38;5;209m" // Warm orange for high
		Yellow     = "\033[38;5;221m" // Gold for medium
		Blue       = "\033[38;5;75m"  // Soft blue for info
		Teal       = "\033[38;5;80m"  // Teal for file paths
		Green      = "\033[38;5;114m" // Soft green for success

		// Neutral colors
		White   = "\033[38;5;255m"
		Dim     = "\033[38;5;243m" // Muted text
		DimBold = "\033[1;38;5;243m"
		VeryDim = "\033[38;5;238m" // Very muted

		// Formatting
		Bold      = "\033[1m"
		Italic    = "\033[3m"
		Underline = "\033[4m"
		Reset     = "\033[0m"
	)

	// Box-drawing characters
	const (
		TopLeft     = "╭"
		TopRight    = "╮"
		BottomLeft  = "╰"
		BottomRight = "╯"
		Horizontal  = "─"
		Vertical    = "│"
		VertLeft    = "├"
		VertRight   = "┤"
	)

	width := 70

	// Group findings by file
	byFile := make(map[string][]Finding)
	var fileOrder []string
	for _, f := range findings {
		if _, exists := byFile[f.File]; !exists {
			fileOrder = append(fileOrder, f.File)
		}
		byFile[f.File] = append(byFile[f.File], f)
	}

	// Count severities
	var critical, high, medium, low int
	for _, f := range findings {
		switch GetSeverityLevel(f.Pattern) {
		case "critical":
			critical++
		case "high":
			high++
		case "medium":
			medium++
		default:
			low++
		}
	}

	// Header box
	fmt.Println()
	fmt.Printf("%s%s%s%s%s\n", Purple, TopLeft, strings.Repeat(Horizontal, width-2), TopRight, Reset)
	
	title := "AZATH SCAN RESULTS"
	padding := (width - 2 - len(title) - 4) / 2 // 4 for icon
	fmt.Printf("%s%s%s  [] %s%s%s%s%s\n", Purple, Vertical, Reset, PurpleBold, title, Reset, strings.Repeat(" ", width-2-len(title)-4-padding), Purple+Vertical+Reset)
	
	// Severity summary bar
	fmt.Printf("%s%s%s\n", Purple, VertLeft+strings.Repeat(Horizontal, width-2)+VertRight, Reset)
	summaryLine := fmt.Sprintf("  %s* %d critical%s  %s* %d high%s  %s* %d medium%s  %s* %d info%s",
		Red, critical, Reset,
		Orange, high, Reset,
		Yellow, medium, Reset,
		Blue, low, Reset)
	fmt.Printf("%s%s%s%s%s%s\n", Purple, Vertical, Reset, summaryLine, strings.Repeat(" ", 0), Purple+Vertical+Reset)
	fmt.Printf("%s%s%s%s%s\n", Purple, BottomLeft, strings.Repeat(Horizontal, width-2), BottomRight, Reset)

	// Findings by file
	for _, file := range fileOrder {
		fileFindings := byFile[file]
		
		// Shorten path
		displayPath := file
		if cwd, err := os.Getwd(); err == nil {
			if rel, err := filepath.Rel(cwd, file); err == nil && !strings.HasPrefix(rel, "..") {
				displayPath = rel
			}
		}

		fmt.Println()
		fmt.Printf("  %s%s%s\n", Teal, displayPath, Reset)
		fmt.Printf("  %s%s%s\n", VeryDim, strings.Repeat("─", len(displayPath)+4), Reset)

		for _, f := range fileFindings {
			icon, color := getModernSeverityStyle(f.Pattern)
			
			lineStr := ""
			if f.Line > 0 {
				lineStr = fmt.Sprintf("%sL%d%s", Dim, f.Line, Reset)
			}

			// Clean pattern name (remove redundant words)
			patternName := f.Pattern
			if len(patternName) > 25 {
				patternName = patternName[:22] + "..."
			}

			fmt.Printf("    %s  %s%-25s%s %s%s%s  %s\n",
				icon, color, patternName, Reset, Dim, f.Match, Reset, lineStr)
		}
	}

	// Footer summary
	fmt.Println()
	fmt.Printf("  %s%s%s\n", VeryDim, strings.Repeat("─", width-4), Reset)
	fmt.Printf("  %s%d%s findings across %s%d%s files\n",
		Bold, len(findings), Reset, Bold, len(byFile), Reset)
	
	// Categories inline
	categories := make(map[string]int)
	for _, f := range findings {
		categories[getCategoryFromPattern(f.Pattern)]++
	}
	
	catParts := []string{}
	for cat, count := range categories {
		catParts = append(catParts, fmt.Sprintf("%s%d %s%s", Dim, count, cat, Reset))
	}
	if len(catParts) > 0 {
		fmt.Printf("  %s\n", strings.Join(catParts, fmt.Sprintf(" %s·%s ", VeryDim, Reset)))
	}
	fmt.Println()
}

// getModernSeverityStyle returns clean, modern icons and colors
func getModernSeverityStyle(pattern string) (string, string) {
	const (
		Red    = "\033[38;5;203m"
		Orange = "\033[38;5;209m"
		Yellow = "\033[38;5;221m"
		Blue   = "\033[38;5;75m"
	)

	level := GetSeverityLevel(pattern)
	switch level {
	case "critical":
		return "◉", Red
	case "high":
		return "◉", Orange
	case "medium":
		return "○", Yellow
	default:
		return "○", Blue
	}
}

// getSeverityLevel determines severity from pattern name
// GetSeverityLevel determines severity from pattern name (exported for main.go)
func GetSeverityLevel(pattern string) string {
	critical := []string{"Password", "Private Key", "Secret", "Credential", "OAuth"}
	high := []string{"API Key", "Token", "Connection", "JWT", "Stripe", "AWS", "Webhook"}
	medium := []string{"Hostname", "Config", "URL", "Redis", "Mongo", "Postgres"}

	for _, c := range critical {
		if strings.Contains(pattern, c) {
			return "critical"
		}
	}
	for _, h := range high {
		if strings.Contains(pattern, h) {
			return "high"
		}
	}
	for _, m := range medium {
		if strings.Contains(pattern, m) {
			return "medium"
		}
	}
	return "low"
}

// getSeverityStyle returns Malazan-themed icon and color
func getSeverityStyle(pattern string) (string, string) {
	const (
		HoodRed     = "\033[38;5;196m"
		HoodCrimson = "\033[38;5;160m"
		DaruAmber   = "\033[38;5;208m"
		DaruGold    = "\033[38;5;214m"
		WarrenTeal  = "\033[38;5;37m"
	)

	critical := []string{"Password", "Private Key", "Secret", "Credential", "OAuth", "Webhook"}
	high := []string{"API Key", "Token", "Connection", "JWT", "Stripe", "AWS"}
	medium := []string{"Hostname", "Config", "Env", "URL"}

	for _, c := range critical {
		if strings.Contains(pattern, c) {
			return "x ", HoodRed // Hood's touch
		}
	}
	for _, h := range high {
		if strings.Contains(pattern, h) {
			return "/ ", HoodCrimson // Battle danger
		}
	}
	for _, m := range medium {
		if strings.Contains(pattern, m) {
			return "Y", DaruAmber // Trident
		}
	}
	return "~", DaruGold // Ancient scroll
}

// getSeverityColor returns ANSI color based on pattern type (legacy)
func getSeverityColor(pattern string) string {
	_, color := getSeverityStyle(pattern)
	return color
}

// getCategoryFromPattern categorizes a finding
func getCategoryFromPattern(pattern string) string {
	switch {
	case strings.Contains(pattern, "Password") || strings.Contains(pattern, "Secret") || strings.Contains(pattern, "Credential"):
		return "Credentials"
	case strings.Contains(pattern, "API") || strings.Contains(pattern, "Token"):
		return "API Keys"
	case strings.Contains(pattern, "Key") || strings.Contains(pattern, "Private"):
		return "Keys"
	case strings.Contains(pattern, "Connection") || strings.Contains(pattern, "Database"):
		return "Database"
	case strings.Contains(pattern, "Config") || strings.Contains(pattern, "Env"):
		return "Config"
	case strings.Contains(pattern, "File"):
		return "Files"
	case strings.Contains(pattern, "Entropy"):
		return "High Entropy"
	default:
		return "Other"
	}
}

