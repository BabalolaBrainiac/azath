// Package scanner/plugin provides the plugin architecture for Azath's pattern detection system.
//
// The plugin system allows extending Azath with custom detection patterns:
//   - Built-in patterns (maintained by Azath team)
//   - Custom patterns (user-defined in config)
//   - External plugins (compiled Go plugins or WASM modules)
//   - Cloud patterns (organization-wide patterns from cloud)
//
// Example usage:
//
//	registry := scanner.NewPatternRegistry()
//	
//	// Register built-in patterns
//	registry.Register(scanner.BuiltInProvider())
//	
//	// Register custom patterns from config
//	customProvider := scanner.CustomPatternProvider(config.CustomPatterns)
//	registry.Register(customProvider)
//	
//	// Use in scanning
//	patterns := registry.GetAllPatterns()
package scanner

import (
	"fmt"
	"regexp"
	"sync"
)

// PatternProvider is the interface for pattern sources
// Implementations provide patterns for secret detection
type PatternProvider interface {
	// Name returns the provider identifier
	Name() string

	// GetPatterns returns all patterns from this provider
	GetPatterns() ([]PluginPattern, error)

	// GetPattern returns a specific pattern by name
	GetPattern(name string) (PluginPattern, bool)

	// Priority returns the provider priority (higher = evaluated first)
	Priority() int

	// Enabled returns whether this provider is active
	Enabled() bool
}

// PluginPattern represents a detection pattern from a plugin
type PluginPattern struct {
	// Name is the unique pattern identifier
	Name string

	// Regex is the compiled regular expression
	Regex *regexp.Regexp

	// Description explains what this pattern detects
	Description string

	// Category groups related patterns (e.g., "aws", "database", "generic")
	Category string

	// Severity indicates the criticality (critical, high, medium, low)
	Severity string

	// Confidence is 0-1 indicating pattern accuracy
	Confidence float64

	// Provider is the name of the providing plugin
	Provider string

	// Tags for filtering and organization
	Tags []string

	// EntropyThreshold for high-entropy detection (0 = disabled)
	EntropyThreshold float64

	// PreFilter is an optional fast check before regex (for performance)
	PreFilter func(line string) bool
}

// Match represents a pattern match in a file
type Match struct {
	Pattern     PluginPattern
	File        string
	Line        int
	Column      int
	Match       string
	Context     string // Surrounding lines for context
	Entropy     float64
	Confidence  float64 // Calculated based on pattern and context
}

// PatternRegistry manages multiple pattern providers
type PatternRegistry struct {
	mu        sync.RWMutex
	providers map[string]PatternProvider
	patterns  map[string]PluginPattern // Cached merged patterns
	cacheMu   sync.RWMutex
}

// NewPatternRegistry creates a new pattern registry
func NewPatternRegistry() *PatternRegistry {
	return &PatternRegistry{
		providers: make(map[string]PatternProvider),
		patterns:  make(map[string]PluginPattern),
	}
}

// Register adds a pattern provider to the registry
func (r *PatternRegistry) Register(provider PatternProvider) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.providers[provider.Name()]; exists {
		return fmt.Errorf("provider %s already registered", provider.Name())
	}

	r.providers[provider.Name()] = provider
	r.invalidateCache()
	return nil
}

// Unregister removes a pattern provider
func (r *PatternRegistry) Unregister(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.providers, name)
	r.invalidateCache()
}

// GetProvider returns a registered provider by name
func (r *PatternRegistry) GetProvider(name string) (PatternProvider, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	provider, ok := r.providers[name]
	return provider, ok
}

// GetAllPatterns returns all patterns from all enabled providers
func (r *PatternRegistry) GetAllPatterns() []PluginPattern {
	r.cacheMu.RLock()
	if len(r.patterns) > 0 {
		// Return cached patterns
		result := make([]PluginPattern, 0, len(r.patterns))
		for _, p := range r.patterns {
			result = append(result, p)
		}
		r.cacheMu.RUnlock()
		return result
	}
	r.cacheMu.RUnlock()

	// Rebuild cache
	r.mu.RLock()
	providers := make([]PatternProvider, 0, len(r.providers))
	for _, p := range r.providers {
		if p.Enabled() {
			providers = append(providers, p)
		}
	}
	r.mu.RUnlock()

	// Sort by priority (higher first)
	for i := 0; i < len(providers); i++ {
		for j := i + 1; j < len(providers); j++ {
			if providers[j].Priority() > providers[i].Priority() {
				providers[i], providers[j] = providers[j], providers[i]
			}
		}
	}

	// Collect patterns
	allPatterns := make(map[string]PluginPattern)
	for _, provider := range providers {
		patterns, err := provider.GetPatterns()
		if err != nil {
			continue // Skip failed providers
		}
		for _, p := range patterns {
			// Prefix with provider to avoid collisions
			key := p.Provider + "/" + p.Name
			allPatterns[key] = p
		}
	}

	// Update cache
	r.cacheMu.Lock()
	r.patterns = allPatterns
	r.cacheMu.Unlock()

	// Return result
	result := make([]PluginPattern, 0, len(allPatterns))
	for _, p := range allPatterns {
		result = append(result, p)
	}
	return result
}

// GetPatternsByCategory returns patterns filtered by category
func (r *PatternRegistry) GetPatternsByCategory(category string) []PluginPattern {
	all := r.GetAllPatterns()
	var filtered []PluginPattern
	for _, p := range all {
		if p.Category == category {
			filtered = append(filtered, p)
		}
	}
	return filtered
}

// GetPatternsBySeverity returns patterns filtered by severity
func (r *PatternRegistry) GetPatternsBySeverity(severity string) []PluginPattern {
	all := r.GetAllPatterns()
	var filtered []PluginPattern
	for _, p := range all {
		if p.Severity == severity {
			filtered = append(filtered, p)
		}
	}
	return filtered
}

// invalidateCache clears the pattern cache
func (r *PatternRegistry) invalidateCache() {
	r.cacheMu.Lock()
	r.patterns = make(map[string]PluginPattern)
	r.cacheMu.Unlock()
}

// ProviderCount returns the number of registered providers
func (r *PatternRegistry) ProviderCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.providers)
}

// BuiltInProvider returns the built-in pattern provider
func BuiltInProvider() PatternProvider {
	return &builtInProvider{
		patterns: getBuiltInPatterns(),
	}
}

// builtInProvider provides Azath's built-in detection patterns
type builtInProvider struct {
	patterns []PluginPattern
}

func (p *builtInProvider) Name() string {
	return "builtin"
}

func (p *builtInProvider) GetPatterns() ([]PluginPattern, error) {
	return p.patterns, nil
}

func (p *builtInProvider) GetPattern(name string) (PluginPattern, bool) {
	for _, pattern := range p.patterns {
		if pattern.Name == name {
			return pattern, true
		}
	}
	return PluginPattern{}, false
}

func (p *builtInProvider) Priority() int {
	return 100 // Built-in patterns have high priority
}

func (p *builtInProvider) Enabled() bool {
	return true
}

// CustomPatternProvider creates a provider from user-defined patterns
type CustomPatternProvider struct {
	name     string
	patterns []PluginPattern
	enabled  bool
	priority int
}

// NewCustomPatternProvider creates a new custom pattern provider
func NewCustomPatternProvider(name string, configs []CustomPatternConfig) *CustomPatternProvider {
	provider := &CustomPatternProvider{
		name:     name,
		patterns: make([]PluginPattern, 0, len(configs)),
		enabled:  true,
		priority: 50, // Lower than built-in
	}

	for _, config := range configs {
		regex, err := regexp.Compile(config.Regex)
		if err != nil {
			continue // Skip invalid patterns
		}

		provider.patterns = append(provider.patterns, PluginPattern{
			Name:        config.Name,
			Regex:       regex,
			Description: config.Description,
			Category:    config.Category,
			Severity:    config.Severity,
			Confidence:  config.Confidence,
			Provider:    name,
			Tags:        config.Tags,
		})
	}

	return provider
}

func (p *CustomPatternProvider) Name() string {
	return p.name
}

func (p *CustomPatternProvider) GetPatterns() ([]PluginPattern, error) {
	return p.patterns, nil
}

func (p *CustomPatternProvider) GetPattern(name string) (PluginPattern, bool) {
	for _, pattern := range p.patterns {
		if pattern.Name == name {
			return pattern, true
		}
	}
	return PluginPattern{}, false
}

func (p *CustomPatternProvider) Priority() int {
	return p.priority
}

func (p *CustomPatternProvider) Enabled() bool {
	return p.enabled
}

// SetEnabled controls whether this provider is active
func (p *CustomPatternProvider) SetEnabled(enabled bool) {
	p.enabled = enabled
}

// CustomPatternConfig defines a user-provided pattern
type CustomPatternConfig struct {
	Name        string
	Regex       string
	Description string
	Category    string
	Severity    string
	Confidence  float64
	Tags        []string
}

// StaticPatternProvider provides a fixed set of patterns
type StaticPatternProvider struct {
	name     string
	patterns []PluginPattern
	priority int
	enabled  bool
}

// NewStaticPatternProvider creates a provider with a static pattern set
func NewStaticPatternProvider(name string, patterns []PluginPattern, priority int) *StaticPatternProvider {
	// Set provider name on all patterns
	for i := range patterns {
		patterns[i].Provider = name
	}

	return &StaticPatternProvider{
		name:     name,
		patterns: patterns,
		priority: priority,
		enabled:  true,
	}
}

func (p *StaticPatternProvider) Name() string {
	return p.name
}

func (p *StaticPatternProvider) GetPatterns() ([]PluginPattern, error) {
	return p.patterns, nil
}

func (p *StaticPatternProvider) GetPattern(name string) (PluginPattern, bool) {
	for _, pattern := range p.patterns {
		if pattern.Name == name {
			return pattern, true
		}
	}
	return PluginPattern{}, false
}

func (p *StaticPatternProvider) Priority() int {
	return p.priority
}

func (p *StaticPatternProvider) Enabled() bool {
	return p.enabled
}

// SetEnabled controls whether this provider is active
func (p *StaticPatternProvider) SetEnabled(enabled bool) {
	p.enabled = enabled
}

// Global registry instance
var (
	globalRegistry     *PatternRegistry
	globalRegistryOnce sync.Once
)

// GlobalPatternRegistry returns the global pattern registry
func GlobalPatternRegistry() *PatternRegistry {
	globalRegistryOnce.Do(func() {
		globalRegistry = NewPatternRegistry()
		// Auto-register built-in provider
		globalRegistry.Register(BuiltInProvider())
	})
	return globalRegistry
}

// ResetGlobalPatternRegistry resets the global registry (for testing)
func ResetGlobalPatternRegistry() {
	globalRegistry = nil
	globalRegistryOnce = sync.Once{}
}

// getBuiltInPatterns converts the legacy patterns to the new format
func getBuiltInPatterns() []PluginPattern {
	var patterns []PluginPattern

	// Convert DefaultPatterns
	for _, p := range DefaultPatterns {
		severity := GetSeverityLevel(p.Name)
		category := getCategoryFromPatternName(p.Name)

		patterns = append(patterns, PluginPattern{
			Name:        p.Name,
			Regex:       p.Regex,
			Description: p.Description,
			Category:    category,
			Severity:    severity,
			Confidence:  0.8,
			Provider:    "builtin",
			Tags:        []string{"builtin"},
		})
	}

	// Convert AdvancedPatterns
	for _, p := range GetAllAdvancedPatterns() {
		severity := GetSeverityLevel(p.Name)
		category := getCategoryFromPatternName(p.Name)

		patterns = append(patterns, PluginPattern{
			Name:        p.Name,
			Regex:       p.Regex,
			Description: p.Description,
			Category:    category,
			Severity:    severity,
			Confidence:  0.85,
			Provider:    "builtin",
			Tags:        []string{"builtin", "advanced"},
		})
	}

	return patterns
}

// getCategoryFromPatternName categorizes patterns
func getCategoryFromPatternName(name string) string {
	switch {
	case containsAny(name, []string{"AWS", "Azure", "GCP", "Google", "Cloud"}):
		return "cloud"
	case containsAny(name, []string{"Postgres", "MySQL", "Mongo", "Redis", "Database", "Connection"}):
		return "database"
	case containsAny(name, []string{"GitHub", "GitLab", "Bitbucket"}):
		return "vcs"
	case containsAny(name, []string{"Stripe", "PayPal", "Square"}):
		return "payment"
	case containsAny(name, []string{"Slack", "Discord", "Twilio", "SendGrid"}):
		return "communication"
	case containsAny(name, []string{"OpenAI", "Anthropic", "Google AI", "Hugging", "Replicate"}):
		return "ai"
	case containsAny(name, []string{"Private Key", "SSH", "PGP", "Certificate"}):
		return "cryptography"
	case containsAny(name, []string{"JWT", "Bearer", "OAuth", "Basic Auth"}):
		return "auth"
	default:
		return "generic"
	}
}

func containsAny(s string, substrs []string) bool {
	for _, substr := range substrs {
		if containsCaseInsensitive(s, substr) {
			return true
		}
	}
	return false
}

func containsCaseInsensitive(s, substr string) bool {
	if len(substr) > len(s) {
		return false
	}
	// Simple case-insensitive check
	sLower := toLower(s)
	substrLower := toLower(substr)
	return contains(sLower, substrLower)
}

func toLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c = c + ('a' - 'A')
		}
		result[i] = c
	}
	return string(result)
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
