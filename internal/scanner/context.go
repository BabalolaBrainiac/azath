package scanner

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// ContextType represents the type of file context
type ContextType int

const (
	ContextProduction ContextType = iota
	ContextStaging
	ContextDevelopment
	ContextTest
	ContextDocumentation
	ContextExample
	ContextConfiguration
	ContextInfrastructure
	ContextSourceCode
	ContextUnknown
)

func (c ContextType) String() string {
	switch c {
	case ContextProduction:
		return "production"
	case ContextStaging:
		return "staging"
	case ContextDevelopment:
		return "development"
	case ContextTest:
		return "test"
	case ContextDocumentation:
		return "documentation"
	case ContextExample:
		return "example"
	case ContextConfiguration:
		return "configuration"
	case ContextInfrastructure:
		return "infrastructure"
	case ContextSourceCode:
		return "source_code"
	default:
		return "unknown"
	}
}

// RepositoryInfo holds information about the repository
type RepositoryInfo struct {
	IsPublic     bool
	IsPrivate    bool
	HasGitHub    bool
	HasGitLab    bool
	HasBitbucket bool
	RemoteURL    string
	mu           sync.RWMutex
}

// FileContext holds context information about a file
type FileContext struct {
	Path           string
	Type           ContextType
	IsTestFile     bool
	IsExampleFile  bool
	IsConfigFile   bool
	IsDocumentation bool
	IsInfrastructure bool
	IsSensitivePath bool
	Language       string
	Framework      string
	ContentSample  []string
}

// SecretContext provides context about where a secret was found
type SecretContext struct {
	FileContext
	LineNumber       int
	LineContent      string
	SurroundingLines []string
	IsAssignment     bool
	IsHardcoded      bool
	IsEnvVarRef      bool
	VariableName     string
	ContextKeywords  []string
}

// ContextAnalyzer analyzes file and repository context
type ContextAnalyzer struct {
	repoInfo *RepositoryInfo
	cache    map[string]*FileContext
	mu       sync.RWMutex
}

// NewContextAnalyzer creates a new context analyzer
func NewContextAnalyzer() *ContextAnalyzer {
	return &ContextAnalyzer{
		repoInfo: detectRepositoryInfo(),
		cache:    make(map[string]*FileContext),
	}
}

// GetRepositoryInfo returns information about the repository
func (ca *ContextAnalyzer) GetRepositoryInfo() *RepositoryInfo {
	ca.repoInfo.mu.RLock()
	defer ca.repoInfo.mu.RUnlock()
	return ca.repoInfo
}

// AnalyzeFile analyzes the context of a file
func (ca *ContextAnalyzer) AnalyzeFile(filepath string) *FileContext {
	// Check cache first
	ca.mu.RLock()
	if cached, ok := ca.cache[filepath]; ok {
		ca.mu.RUnlock()
		return cached
	}
	ca.mu.RUnlock()

	ctx := &FileContext{
		Path: filepath,
	}

	// Determine file type and context
	ctx.Type = ca.determineContextType(filepath)
	ctx.IsTestFile = ca.isTestFile(filepath)
	ctx.IsExampleFile = ca.isExampleFile(filepath)
	ctx.IsConfigFile = ca.isConfigFile(filepath)
	ctx.IsDocumentation = ca.isDocumentationFile(filepath)
	ctx.IsInfrastructure = ca.isInfrastructureFile(filepath)
	ctx.IsSensitivePath = ca.isSensitivePath(filepath)
	ctx.Language = ca.detectLanguage(filepath)
	ctx.Framework = ca.detectFramework(filepath)

	// Cache result
	ca.mu.Lock()
	ca.cache[filepath] = ctx
	ca.mu.Unlock()

	return ctx
}

// AnalyzeSecretContext analyzes the context around a secret
func (ca *ContextAnalyzer) AnalyzeSecretContext(filepath string, lineNum int, lineContent string, fileContent []string) *SecretContext {
	fileCtx := ca.AnalyzeFile(filepath)

	ctx := &SecretContext{
		FileContext:      *fileCtx,
		LineNumber:       lineNum,
		LineContent:      lineContent,
		SurroundingLines: ca.getSurroundingLines(fileContent, lineNum),
		IsAssignment:     ca.isAssignment(lineContent),
		IsHardcoded:      ca.isHardcodedSecret(lineContent),
		IsEnvVarRef:      ca.isEnvVarReference(lineContent),
		VariableName:     ca.extractVariableName(lineContent),
		ContextKeywords:  ca.extractContextKeywords(fileContent, lineNum),
	}

	return ctx
}

// determineContextType determines the overall context type of a file
func (ca *ContextAnalyzer) determineContextType(path string) ContextType {
	lower := strings.ToLower(path)
	base := filepath.Base(lower)

	// Check for environment indicators
	if strings.Contains(lower, ".prod.") || strings.Contains(lower, ".production.") ||
		strings.Contains(lower, "/prod/") || strings.Contains(lower, "/production/") ||
		base == ".env.production" {
		return ContextProduction
	}

	if strings.Contains(lower, ".staging.") || strings.Contains(lower, "/staging/") ||
		base == ".env.staging" {
		return ContextStaging
	}

	if strings.Contains(lower, ".dev.") || strings.Contains(lower, ".development.") ||
		strings.Contains(lower, "/dev/") || strings.Contains(lower, "/development/") ||
		base == ".env.development" || base == ".env.local" {
		return ContextDevelopment
	}

	// Test files
	if ca.isTestFile(path) {
		return ContextTest
	}

	// Example/demo files
	if ca.isExampleFile(path) {
		return ContextExample
	}

	// Documentation
	if ca.isDocumentationFile(path) {
		return ContextDocumentation
	}

	// Configuration
	if ca.isConfigFile(path) {
		return ContextConfiguration
	}

	// Infrastructure
	if ca.isInfrastructureFile(path) {
		return ContextInfrastructure
	}

	// Source code
	if ca.isSourceCodeFile(path) {
		return ContextSourceCode
	}

	return ContextUnknown
}

// isTestFile checks if a file is a test file
func (ca *ContextAnalyzer) isTestFile(path string) bool {
	lower := strings.ToLower(path)
	patterns := []string{
		"_test.",
		"_spec.",
		".test.",
		"__tests__",
		"/test/",
		"/tests/",
		"/spec/",
		"/specs/",
		"test_",
		"tests/",
		"testing/",
	}

	for _, pattern := range patterns {
		if strings.Contains(lower, pattern) {
			return true
		}
	}
	return false
}

// isExampleFile checks if a file contains example/demo data
func (ca *ContextAnalyzer) isExampleFile(path string) bool {
	lower := strings.ToLower(path)
	patterns := []string{
		"example",
		"demo",
		"sample",
		"mock",
		"fixture",
		"placeholder",
		"/examples/",
		"/demos/",
		"/samples/",
		"/fixtures/",
		"/mocks/",
	}

	for _, pattern := range patterns {
		if strings.Contains(lower, pattern) {
			return true
		}
	}
	return false
}

// isConfigFile checks if a file is a configuration file
func (ca *ContextAnalyzer) isConfigFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	base := strings.ToLower(filepath.Base(path))

	configExts := []string{
		".json", ".yaml", ".yml", ".toml", ".xml", ".ini",
		".conf", ".config", ".cfg", ".properties",
	}

	for _, cext := range configExts {
		if ext == cext {
			return true
		}
	}

	// Check for .env files
	if strings.HasPrefix(base, ".env") {
		return true
	}

	// Check for config in filename
	configPatterns := []string{
		"config", "configuration", "settings", "options",
	}
	for _, pattern := range configPatterns {
		if strings.Contains(base, pattern) {
			return true
		}
	}

	return false
}

// isDocumentationFile checks if a file is documentation
func (ca *ContextAnalyzer) isDocumentationFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	base := strings.ToLower(filepath.Base(path))

	docExts := []string{
		".md", ".mdx", ".rst", ".txt", ".adoc",
	}

	for _, dext := range docExts {
		if ext == dext {
			return true
		}
	}

	docPatterns := []string{
		"readme", "changelog", "contributing", "license",
		"copying", "notice", "authors", "maintainers",
	}

	for _, pattern := range docPatterns {
		if strings.Contains(base, pattern) {
			return true
		}
	}

	return false
}

// isInfrastructureFile checks if a file is infrastructure-related
func (ca *ContextAnalyzer) isInfrastructureFile(path string) bool {
	lower := strings.ToLower(path)
	patterns := []string{
		"dockerfile", "docker-compose", ".dockerignore",
		".tf", ".tfvars", ".terraform",
		".yaml" + string(filepath.Separator) + ".yml", // Kubernetes
		"k8s", "kubernetes",
		"helm", "chart.yaml", "values.yaml",
		"ansible", ".cfg", ".playbook",
		"cloudformation", ".sam",
		"serverless.yml", "serverless.yaml",
		".github/workflows", ".gitlab-ci",
		"jenkins", ".drone.yml",
		"vagrantfile", "packer",
	}

	for _, pattern := range patterns {
		if strings.Contains(lower, pattern) {
			return true
		}
	}

	return false
}

// isSensitivePath checks if a path is in a sensitive location
func (ca *ContextAnalyzer) isSensitivePath(path string) bool {
	lower := strings.ToLower(path)
	sensitivePatterns := []string{
		".ssh/", ".aws/", ".kube/", ".docker/",
		"/etc/", "/secrets/", "/credentials/",
		"private", "secret", "credential",
	}

	for _, pattern := range sensitivePatterns {
		if strings.Contains(lower, pattern) {
			return true
		}
	}
	return false
}

// isSourceCodeFile checks if a file is source code
func (ca *ContextAnalyzer) isSourceCodeFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	sourceExts := []string{
		".go", ".js", ".ts", ".jsx", ".tsx",
		".py", ".rb", ".php", ".java", ".cs",
		".cpp", ".c", ".h", ".hpp", ".rs",
		".swift", ".kt", ".scala", ".clj",
		".ex", ".exs", ".erl", ".hs",
		".sh", ".bash", ".zsh", ".fish",
		".ps1", ".bat", ".cmd",
	}

	for _, sext := range sourceExts {
		if ext == sext {
			return true
		}
	}
	return false
}

// detectLanguage detects the programming language of a file
func (ca *ContextAnalyzer) detectLanguage(path string) string {
	ext := strings.ToLower(filepath.Ext(path))

	languageMap := map[string]string{
		".go":    "go",
		".js":    "javascript",
		".ts":    "typescript",
		".jsx":   "javascript",
		".tsx":   "typescript",
		".py":    "python",
		".rb":    "ruby",
		".php":   "php",
		".java":  "java",
		".cs":    "csharp",
		".cpp":   "cpp",
		".c":     "c",
		".rs":    "rust",
		".swift": "swift",
		".kt":    "kotlin",
	}

	if lang, ok := languageMap[ext]; ok {
		return lang
	}
	return ""
}

// detectFramework attempts to detect the framework used
func (ca *ContextAnalyzer) detectFramework(path string) string {
	lower := strings.ToLower(path)

	// React/Next.js
	if strings.Contains(lower, ".jsx") || strings.Contains(lower, ".tsx") ||
		strings.Contains(lower, "/pages/") || strings.Contains(lower, "/app/") {
		return "react"
	}

	// Django
	if strings.Contains(lower, "settings.py") || strings.Contains(lower, "models.py") {
		return "django"
	}

	// Rails
	if strings.Contains(lower, "config/routes.rb") || strings.Contains(lower, "gemfile") {
		return "rails"
	}

	// Laravel
	if strings.Contains(lower, ".env") && strings.Contains(lower, "/config/") {
		return "laravel"
	}

	// Spring Boot
	if strings.Contains(lower, "application.properties") || strings.Contains(lower, "application.yml") {
		return "spring"
	}

	return ""
}

// isAssignment checks if a line contains a variable assignment
func (ca *ContextAnalyzer) isAssignment(line string) bool {
	assignmentPatterns := []string{
		`=`, `:`, `:=`, `::`,
	}

	for _, pattern := range assignmentPatterns {
		if strings.Contains(line, pattern) {
			return true
		}
	}
	return false
}

// isHardcodedSecret checks if a secret appears to be hardcoded
func (ca *ContextAnalyzer) isHardcodedSecret(line string) bool {
	// Check for quotes containing long strings (likely secrets)
	quotedPattern := regexp.MustCompile(`['"` + "`" + `][a-zA-Z0-9\-_]{16,}['"` + "`" + `]`)
	if quotedPattern.MatchString(line) {
		return true
	}

	// Check for direct assignment without variable reference
	if strings.Contains(line, `"`) || strings.Contains(line, `'`) || strings.Contains(line, "`") {
		// Contains a string literal
		if !strings.Contains(line, "$") && !strings.Contains(line, "{") {
			// Likely hardcoded if no variable interpolation
			return true
		}
	}

	return false
}

// isEnvVarReference checks if the line references an environment variable
func (ca *ContextAnalyzer) isEnvVarReference(line string) bool {
	patterns := []string{
		"process.env", "os.getenv", "os.environ",
		"env[", "ENV[", "ENV.",
		"getenv", "System.getenv",
		"os.LookupEnv", "os.GetEnv",
	}

	lower := strings.ToLower(line)
	for _, pattern := range patterns {
		if strings.Contains(lower, pattern) {
			return true
		}
	}
	return false
}

// extractVariableName extracts the variable name from an assignment
func (ca *ContextAnalyzer) extractVariableName(line string) string {
	// Pattern: variable = value or variable: value
	varPattern := regexp.MustCompile(`(?i)(?:const|let|var|export)?\s*([a-zA-Z_][a-zA-Z0-9_]*)\s*[:=]`)
	matches := varPattern.FindStringSubmatch(line)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// extractContextKeywords extracts relevant keywords from surrounding context
func (ca *ContextAnalyzer) extractContextKeywords(lines []string, lineNum int) []string {
	keywords := make([]string, 0)
	
	// Keywords that indicate sensitive context
	sensitiveKeywords := []string{
		"password", "secret", "token", "key", "credential",
		"auth", "private", "certificate", "encrypt",
		"api", "oauth", "jwt", "session", "signing",
	}

	start := lineNum - 5
	if start < 0 {
		start = 0
	}
	end := lineNum + 5
	if end > len(lines) {
		end = len(lines)
	}

	for i := start; i < end && i < len(lines); i++ {
		lower := strings.ToLower(lines[i])
		for _, kw := range sensitiveKeywords {
			if strings.Contains(lower, kw) {
				keywords = append(keywords, kw)
			}
		}
	}

	// Deduplicate
	seen := make(map[string]bool)
	unique := make([]string, 0)
	for _, kw := range keywords {
		if !seen[kw] {
			seen[kw] = true
			unique = append(unique, kw)
		}
	}

	return unique
}

// getSurroundingLines gets lines around the secret
func (ca *ContextAnalyzer) getSurroundingLines(lines []string, lineNum int) []string {
	start := lineNum - 3
	if start < 1 {
		start = 1
	}
	end := lineNum + 3
	if end > len(lines) {
		end = len(lines)
	}

	result := make([]string, 0, end-start+1)
	for i := start; i <= end && i <= len(lines); i++ {
		result = append(result, lines[i-1])
	}
	return result
}

// detectRepositoryInfo detects repository information
func detectRepositoryInfo() *RepositoryInfo {
	info := &RepositoryInfo{}

	// Try to detect if this is a git repository
	if _, err := os.Stat(".git"); err == nil {
		// Try to get remote URL
		if file, err := os.Open(".git/config"); err == nil {
			defer file.Close()
			scanner := bufio.NewScanner(file)
			inRemote := false
			for scanner.Scan() {
				line := scanner.Text()
				if strings.HasPrefix(line, "[remote") {
					inRemote = true
					continue
				}
				if inRemote && strings.HasPrefix(strings.TrimSpace(line), "url") {
					parts := strings.SplitN(line, "=", 2)
					if len(parts) == 2 {
						url := strings.TrimSpace(parts[1])
						info.RemoteURL = url
						if strings.Contains(url, "github.com") {
							info.HasGitHub = true
						} else if strings.Contains(url, "gitlab") {
							info.HasGitLab = true
						} else if strings.Contains(url, "bitbucket") {
							info.HasBitbucket = true
						}
						break
					}
				}
			}
		}
	}

	// Check for GitHub Actions (indicates public repo likely)
	if _, err := os.Stat(".github/workflows"); err == nil {
		info.HasGitHub = true
	}

	return info
}

// CalculateRiskScore calculates a risk score based on context
func (ctx *SecretContext) CalculateRiskScore() float64 {
	score := 0.0

	// Base score by context type
	switch ctx.Type {
	case ContextProduction:
		score += 1.0
	case ContextStaging:
		score += 0.7
	case ContextDevelopment:
		score += 0.3
	case ContextTest:
		score += 0.1
	case ContextExample:
		score += 0.05
	default:
		score += 0.5
	}

	// Adjust for file type
	if ctx.IsTestFile {
		score *= 0.5
	}
	if ctx.IsExampleFile {
		score *= 0.3
	}
	if ctx.IsDocumentation {
		score *= 0.2
	}
	if ctx.IsConfigFile {
		score *= 1.2
	}
	if ctx.IsInfrastructure {
		score *= 1.1
	}
	if ctx.IsSensitivePath {
		score *= 1.3
	}

	// Adjust for how the secret is used
	if ctx.IsHardcoded {
		score *= 1.2
	}
	if ctx.IsEnvVarRef {
		score *= 0.3
	}

	// Adjust for context keywords
	if len(ctx.ContextKeywords) > 0 {
		score += float64(len(ctx.ContextKeywords)) * 0.05
	}

	// Cap at 1.0
	if score > 1.0 {
		score = 1.0
	}

	return score
}

// GetSeverityFromRiskScore converts a risk score to severity level
func GetSeverityFromRiskScore(score float64) Severity {
	switch {
	case score >= 0.8:
		return SeverityCritical
	case score >= 0.6:
		return SeverityHigh
	case score >= 0.4:
		return SeverityMedium
	case score >= 0.2:
		return SeverityLow
	default:
		return SeverityInfo
	}
}
