// Package tier provides tier management for Azath's multi-tier architecture.
// It distinguishes between CORE (free), PRO, and ENTERPRISE feature sets.
//
// The tier system is designed to be:
//   - Runtime-configurable for testing and gradual rollouts
//   - License-key aware for PRO/ENTERPRISE validation
//   - Environment-variable friendly for CI/CD integration
//   - Thread-safe for concurrent access
//
// Example usage:
//
//	tier := tier.NewFromEnvironment()
//	if tier.HasFeature(features.AIEnhancedDetection) {
//	    // Use AI-enhanced detection
//	}
//
// Architecture Overview:
//
//	┌─────────────────────────────────────────────────────────────┐
//	│                    Tier Management                          │
//	├─────────────────────────────────────────────────────────────┤
//	│  CoreTier       → Basic scanning, git hooks, local MCP      │
//	│  ProTier        → AI detection, cloud sync, team policies   │
//	│  EnterpriseTier → CI/CD, SSO, audit logs, self-hosted       │
//	└─────────────────────────────────────────────────────────────┘
package tier

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// LicenseVerifier is a function that validates a raw license string cryptographically.
// The licensing package provides licensing.VerifyLicenseKey as the canonical implementation.
// It is injected via WithLicenseVerifier to avoid a circular import between tier and licensing.
type LicenseVerifier func(licenseStr string) error

// Tier represents the product tier level
type Tier int

const (
	// CoreTier provides basic scanning, git hooks, and local MCP
	// This is the default, open-source tier available to all users
	CoreTier Tier = iota

	// ProTier adds advanced AI detection, cloud sync, and team capabilities
	// Requires a valid PRO license key
	ProTier

	// EnterpriseTier adds CI/CD integration, SSO, audit logging, and priority support
	// Requires a valid ENTERPRISE license key
	EnterpriseTier
)

// TierNames maps tiers to their string representations
var TierNames = map[Tier]string{
	CoreTier:       "core",
	ProTier:        "pro",
	EnterpriseTier: "enterprise",
}

// String returns the human-readable tier name
func (t Tier) String() string {
	if name, ok := TierNames[t]; ok {
		return name
	}
	return "unknown"
}

// MarshalJSON implements json.Marshaler for Tier
func (t Tier) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}

// UnmarshalJSON implements json.Unmarshaler for Tier
func (t *Tier) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	*t = ParseTier(s)
	return nil
}

// ParseTier converts a string to a Tier (case-insensitive)
// Recognized aliases:
//   - Core: "core", "free", "oss", "open-source", "community"
//   - Pro: "pro", "professional", "paid"
//   - Enterprise: "enterprise", "ent", "business", "org"
func ParseTier(s string) Tier {
	switch strings.ToLower(s) {
	case "enterprise", "ent", "business", "org", "organization":
		return EnterpriseTier
	case "pro", "professional", "paid", "premium":
		return ProTier
	case "core", "free", "oss", "open-source", "community", "":
		return CoreTier
	default:
		return CoreTier
	}
}

// Feature represents a capability that can be tier-gated
type Feature string

// Feature definitions - organized by tier
const (
	// ═══════════════════════════════════════════════════════════════
	// CORE TIER FEATURES (Always Available)
	// ═══════════════════════════════════════════════════════════════
	FeatureBasicScanning    Feature = "basic_scanning"
	FeatureGitHooks         Feature = "git_hooks"
	FeatureLocalMCP         Feature = "local_mcp"
	FeatureFileWatching     Feature = "file_watching"
	FeatureEntropyDetection Feature = "entropy_detection"
	FeatureConfigScanning   Feature = "config_scanning"
	FeatureBasicPatterns    Feature = "basic_patterns"
	FeatureAllowlist        Feature = "allowlist"

	// ═══════════════════════════════════════════════════════════════
	// PRO TIER FEATURES
	// ═══════════════════════════════════════════════════════════════
	FeatureAIEnhancedDetection Feature = "ai_enhanced_detection"
	FeatureCloudSync           Feature = "cloud_sync"
	FeatureTeamPolicies        Feature = "team_policies"
	FeatureAdvancedReporting   Feature = "advanced_reporting"
	FeatureSlackIntegration    Feature = "slack_integration"
	FeatureCustomPatterns      Feature = "custom_patterns"
	FeatureHistoryTracking     Feature = "history_tracking"
	FeaturePrioritySupport     Feature = "priority_support"
	FeatureDocumentScanning    Feature = "document_scanning"

	// ═══════════════════════════════════════════════════════════════
	// ENTERPRISE TIER FEATURES
	// ═══════════════════════════════════════════════════════════════
	FeatureCICDIntegration    Feature = "cicd_integration"
	FeaturePolicyManagement   Feature = "policy_management"
	FeatureAuditLogs          Feature = "audit_logs"
	FeatureComplianceReports  Feature = "compliance_reports"
	FeatureSSO                Feature = "sso"
	FeatureSecretRemediation  Feature = "secret_remediation"
	FeatureSelfHosted         Feature = "self_hosted"
	FeatureAdminDashboard     Feature = "admin_dashboard"
	FeatureAdvancedAnalytics  Feature = "advanced_analytics"
	FeatureSCIMProvisioning   Feature = "scim_provisioning"
)

// FeatureMetadata contains detailed information about each feature
type FeatureMetadata struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	MinTier     Tier   `json:"min_tier"`
	Category    string `json:"category"`
	UpgradeCTA  string `json:"upgrade_cta,omitempty"`
}

// FeatureRegistry contains metadata for all features
var FeatureRegistry = map[Feature]FeatureMetadata{
	// Core features
	FeatureBasicScanning: {
		Name:        "Basic Secret Scanning",
		Description: "Scan files for API keys, tokens, and credentials using 100+ built-in patterns",
		MinTier:     CoreTier,
		Category:    "scanning",
	},
	FeatureGitHooks: {
		Name:        "Git Pre-commit Hooks",
		Description: "Automatic scanning before each git commit to prevent secret leakage",
		MinTier:     CoreTier,
		Category:    "integration",
	},
	FeatureLocalMCP: {
		Name:        "Local MCP Server",
		Description: "Claude Desktop and AI assistant integration for local development",
		MinTier:     CoreTier,
		Category:    "integration",
	},
	FeatureFileWatching: {
		Name:        "Real-time File Watching",
		Description: "Monitor files for changes and scan automatically in development",
		MinTier:     CoreTier,
		Category:    "scanning",
	},
	FeatureEntropyDetection: {
		Name:        "Entropy-based Detection",
		Description: "Detect high-entropy strings that may be secrets",
		MinTier:     CoreTier,
		Category:    "detection",
	},
	FeatureConfigScanning: {
		Name:        "Configuration File Scanning",
		Description: "Scan .env, .yaml, .json, and other config files for secrets",
		MinTier:     CoreTier,
		Category:    "scanning",
	},
	FeatureBasicPatterns: {
		Name:        "Basic Pattern Library",
		Description: "Access to 100+ pre-built secret detection patterns",
		MinTier:     CoreTier,
		Category:    "detection",
	},
	FeatureAllowlist: {
		Name:        "Allowlist Management",
		Description: "Mark known-safe patterns to reduce false positives",
		MinTier:     CoreTier,
		Category:    "management",
	},

	// Pro features
	FeatureAIEnhancedDetection: {
		Name:        "AI-Powered Detection",
		Description: "Reduce false positives by 80% with machine learning-based detection",
		MinTier:     ProTier,
		Category:    "detection",
		UpgradeCTA:  "Upgrade to PRO for AI-enhanced detection with 80% fewer false positives",
	},
	FeatureCloudSync: {
		Name:        "Cloud Dashboard Sync",
		Description: "Sync findings to Azath Cloud dashboard for centralized visibility",
		MinTier:     ProTier,
		Category:    "cloud",
		UpgradeCTA:  "Track findings over time with Azath Cloud - upgrade to PRO",
	},
	FeatureTeamPolicies: {
		Name:        "Team Policies",
		Description: "Share detection policies and configurations across your team",
		MinTier:     ProTier,
		Category:    "management",
		UpgradeCTA:  "Enable team-wide policies with PRO",
	},
	FeatureAdvancedReporting: {
		Name:        "Advanced Reporting",
		Description: "Generate detailed PDF and HTML reports with trend analysis",
		MinTier:     ProTier,
		Category:    "reporting",
		UpgradeCTA:  "Get advanced reports with PRO",
	},
	FeatureSlackIntegration: {
		Name:        "Slack Integration",
		Description: "Get real-time alerts in Slack when secrets are detected",
		MinTier:     ProTier,
		Category:    "integration",
		UpgradeCTA:  "Enable Slack notifications with PRO",
	},
	FeatureCustomPatterns: {
		Name:        "Custom Pattern Editor",
		Description: "GUI editor for creating organization-specific detection patterns",
		MinTier:     ProTier,
		Category:    "detection",
		UpgradeCTA:  "Create custom patterns with PRO - perfect for internal APIs",
	},
	FeatureHistoryTracking: {
		Name:        "Scan History",
		Description: "Track secret detection history and trends over time",
		MinTier:     ProTier,
		Category:    "management",
		UpgradeCTA:  "See trends and history with PRO",
	},
	FeaturePrioritySupport: {
		Name:        "Priority Support",
		Description: "Get priority email support with 24-hour response time",
		MinTier:     ProTier,
		Category:    "support",
		UpgradeCTA:  "Get priority support with PRO",
	},
	FeatureDocumentScanning: {
		Name:        "Document Scanning",
		Description: "Scan PDF, Word, and Excel documents for embedded secrets",
		MinTier:     ProTier,
		Category:    "scanning",
		UpgradeCTA:  "Scan documents for secrets with PRO",
	},

	// Enterprise features
	FeatureCICDIntegration: {
		Name:        "CI/CD Integration",
		Description: "Native integrations for GitHub Actions, GitLab CI, CircleCI, Jenkins, and more",
		MinTier:     EnterpriseTier,
		Category:    "integration",
		UpgradeCTA:  "Enable CI/CD scanning for your organization - contact sales",
	},
	FeaturePolicyManagement: {
		Name:        "Policy Management",
		Description: "Organization-wide security policies with enforcement and compliance tracking",
		MinTier:     EnterpriseTier,
		Category:    "management",
		UpgradeCTA:  "Manage security policies across your organization",
	},
	FeatureAuditLogs: {
		Name:        "Audit Logs",
		Description: "Detailed audit trail of all scans, findings, and administrative actions",
		MinTier:     EnterpriseTier,
		Category:    "compliance",
		UpgradeCTA:  "Get audit logs for compliance - upgrade to Enterprise",
	},
	FeatureComplianceReports: {
		Name:        "Compliance Reports",
		Description: "Generate SOC2, ISO 27001, and custom compliance reports",
		MinTier:     EnterpriseTier,
		Category:    "compliance",
		UpgradeCTA:  "Generate compliance reports for auditors",
	},
	FeatureSSO: {
		Name:        "SSO/SAML",
		Description: "Single sign-on with SAML 2.0, OIDC, and SCIM provisioning",
		MinTier:     EnterpriseTier,
		Category:    "security",
		UpgradeCTA:  "Enable SSO for your team",
	},
	FeatureSecretRemediation: {
		Name:        "Secret Remediation",
		Description: "Automated secret rotation and remediation workflows",
		MinTier:     EnterpriseTier,
		Category:    "remediation",
		UpgradeCTA:  "Automate secret remediation with Enterprise",
	},
	FeatureSelfHosted: {
		Name:        "Self-Hosted Deployment",
		Description: "Deploy Azath on your own infrastructure with air-gapped support",
		MinTier:     EnterpriseTier,
		Category:    "deployment",
		UpgradeCTA:  "Deploy on-premise with Enterprise",
	},
	FeatureAdminDashboard: {
		Name:        "Admin Dashboard",
		Description: "Centralized administration for users, policies, and settings",
		MinTier:     EnterpriseTier,
		Category:    "management",
		UpgradeCTA:  "Get admin controls with Enterprise",
	},
	FeatureAdvancedAnalytics: {
		Name:        "Advanced Analytics",
		Description: "Organization-wide security metrics, trends, and risk scoring",
		MinTier:     EnterpriseTier,
		Category:    "analytics",
		UpgradeCTA:  "Get organization-wide analytics with Enterprise",
	},
	FeatureSCIMProvisioning: {
		Name:        "SCIM Provisioning",
		Description: "Automatic user provisioning and deprovisioning via SCIM",
		MinTier:     EnterpriseTier,
		Category:    "security",
		UpgradeCTA:  "Enable automated user provisioning with Enterprise",
	},
}

// Manager handles tier configuration and validation
// It is safe for concurrent use across multiple goroutines.
type Manager struct {
	mu               sync.RWMutex
	tier             Tier
	license          string
	valid            bool
	validatedAt      time.Time
	features         map[Feature]bool
	featureCallbacks map[Feature][]func(bool)

	// licenseVerifier performs cryptographic signature verification on the license key.
	// Injected via WithLicenseVerifier to avoid a circular import with internal/licensing.
	// When nil, only format validation is performed (allows core tier without a verifier).
	licenseVerifier LicenseVerifier
}

// NewManager creates a tier manager with the specified tier level.
func NewManager(t Tier, opts ...ManagerOption) *Manager {
	m := &Manager{
		tier:             t,
		features:         make(map[Feature]bool),
		featureCallbacks: make(map[Feature][]func(bool)),
		valid:            t == CoreTier, // Core tier is always valid without a license
	}
	for _, opt := range opts {
		opt(m)
	}
	return m
}

// ManagerOption configures a tier Manager.
type ManagerOption func(*Manager)

// WithLicenseVerifier injects a cryptographic license verifier.
// Pass licensing.VerifyLicenseKey from internal/licensing to enable Ed25519 validation.
// When not set, only format-based validation is performed.
func WithLicenseVerifier(v LicenseVerifier) ManagerOption {
	return func(m *Manager) {
		m.licenseVerifier = v
	}
}

// NewFromEnvironment creates a tier manager from environment variables.
// To enable full Ed25519 signature verification, pass WithLicenseVerifier(licensing.VerifyLicenseKey)
// when constructing the manager.
//
// Recognized environment variables:
//   - AZATH_TIER: "core", "pro", or "enterprise"
//   - AZATH_LICENSE: License key for PRO/ENTERPRISE tiers
//   - AZATH_LICENSE_FILE: Path to a file containing the license key
func NewFromEnvironment(opts ...ManagerOption) *Manager {
	tierStr := os.Getenv("AZATH_TIER")
	license := os.Getenv("AZATH_LICENSE")

	if licenseFile := os.Getenv("AZATH_LICENSE_FILE"); licenseFile != "" && license == "" {
		if data, err := os.ReadFile(licenseFile); err == nil {
			license = strings.TrimSpace(string(data))
		}
	}

	parsedTier := ParseTier(tierStr)

	m := &Manager{
		tier:             parsedTier,
		license:          license,
		features:         make(map[Feature]bool),
		featureCallbacks: make(map[Feature][]func(bool)),
	}
	for _, opt := range opts {
		opt(m)
	}

	if parsedTier > CoreTier {
		m.valid = m.validateLicense()
		if m.valid {
			m.validatedAt = time.Now()
		} else {
			m.tier = CoreTier
		}
	} else {
		m.valid = true
		m.validatedAt = time.Now()
	}

	return m
}

// CurrentTier returns the current active tier
func (m *Manager) CurrentTier() Tier {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.tier
}

// IsValid returns whether the current tier configuration is valid
func (m *Manager) IsValid() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.valid
}

// ValidatedAt returns when the license was last validated
func (m *Manager) ValidatedAt() time.Time {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.validatedAt
}

// HasTier returns true if the current tier is at least the specified tier
func (m *Manager) HasTier(minTier Tier) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.tier >= minTier && m.valid
}

// IsCore returns true if running on CORE tier only
func (m *Manager) IsCore() bool {
	return m.HasTier(CoreTier) && !m.HasTier(ProTier)
}

// IsPro returns true if running on PRO or higher tier
func (m *Manager) IsPro() bool {
	return m.HasTier(ProTier)
}

// IsEnterprise returns true if running on ENTERPRISE tier
func (m *Manager) IsEnterprise() bool {
	return m.HasTier(EnterpriseTier)
}

// SetFeatureOverride enables or disables a specific feature regardless of tier
// This is useful for testing, gradual feature rollouts, and A/B testing
func (m *Manager) SetFeatureOverride(feature Feature, enabled bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	oldEnabled := m.features[feature]
	m.features[feature] = enabled

	// Notify callbacks if state changed
	if oldEnabled != enabled {
		if callbacks, ok := m.featureCallbacks[feature]; ok {
			for _, cb := range callbacks {
				go cb(enabled) // Async notification
			}
		}
	}
}

// HasFeature returns true if a feature is available in the current tier
// or if it has been explicitly enabled via override
func (m *Manager) HasFeature(feature Feature) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Check for explicit override first
	if enabled, ok := m.features[feature]; ok {
		return enabled
	}

	// Fall back to tier-based availability
	return m.isFeatureInTier(feature, m.tier)
}

// RequireFeature returns an error if the feature is not available
func (m *Manager) RequireFeature(feature Feature) error {
	if !m.HasFeature(feature) {
		meta, ok := FeatureRegistry[feature]
		if !ok {
			return fmt.Errorf("feature %q is not available in your tier", feature)
		}
		return fmt.Errorf("feature %q requires %s tier (current: %s)",
			meta.Name, meta.MinTier.String(), m.CurrentTier().String())
	}
	return nil
}

// GetFeatureMetadata returns metadata for a feature
func (m *Manager) GetFeatureMetadata(feature Feature) (FeatureMetadata, bool) {
	meta, ok := FeatureRegistry[feature]
	return meta, ok
}

// GetUpgradeCTA returns the upgrade call-to-action for a feature
func (m *Manager) GetUpgradeCTA(feature Feature) string {
	if m.HasFeature(feature) {
		return ""
	}

	meta, ok := FeatureRegistry[feature]
	if !ok {
		return ""
	}

	return meta.UpgradeCTA
}

// RegisterFeatureCallback registers a callback for feature state changes
func (m *Manager) RegisterFeatureCallback(feature Feature, callback func(bool)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.featureCallbacks[feature] = append(m.featureCallbacks[feature], callback)
}

// isFeatureInTier determines if a feature is available in a specific tier
func (m *Manager) isFeatureInTier(feature Feature, tier Tier) bool {
	meta, exists := FeatureRegistry[feature]
	if !exists {
		// Unknown features default to requiring enterprise
		return tier >= EnterpriseTier
	}

	return tier >= meta.MinTier
}

// ListAvailableFeatures returns all features available in the current tier
func (m *Manager) ListAvailableFeatures() []FeatureMetadata {
	m.mu.RLock()
	tier := m.tier
	m.mu.RUnlock()

	var available []FeatureMetadata
	for _, meta := range FeatureRegistry {
		if tier >= meta.MinTier {
			available = append(available, meta)
		}
	}
	return available
}

// ListUpgradeableFeatures returns features available in higher tiers
func (m *Manager) ListUpgradeableFeatures() []FeatureMetadata {
	m.mu.RLock()
	tier := m.tier
	m.mu.RUnlock()

	var upgradeable []FeatureMetadata
	for _, meta := range FeatureRegistry {
		if tier < meta.MinTier {
			upgradeable = append(upgradeable, meta)
		}
	}
	return upgradeable
}

// validateLicense validates the license key for paid tiers.
// Format check is always performed. When a LicenseVerifier has been injected
// via WithLicenseVerifier, full Ed25519 signature verification is performed.
func (m *Manager) validateLicense() bool {
	if m.license == "" {
		return false
	}
	if len(m.license) < 20 {
		return false
	}
	if !strings.HasPrefix(m.license, "AZATH-") && !strings.HasPrefix(m.license, "azath_") {
		return false
	}
	if m.licenseVerifier != nil {
		if err := m.licenseVerifier(m.license); err != nil {
			return false
		}
	}
	return true
}

// License returns the current license key (masked for security)
func (m *Manager) License() string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(m.license) <= 8 {
		return "****"
	}

	return m.license[:4] + "****" + m.license[len(m.license)-4:]
}

// RawLicense returns the unmasked license key (use with caution)
func (m *Manager) RawLicense() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.license
}

// Info returns a snapshot of the current tier configuration
func (m *Manager) Info() TierInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	available := make([]string, 0)
	for feature, meta := range FeatureRegistry {
		if m.tier >= meta.MinTier {
			available = append(available, string(feature))
		}
	}

	return TierInfo{
		Tier:              m.tier.String(),
		Valid:             m.valid,
		License:           m.License(),
		ValidatedAt:       m.validatedAt,
		AvailableFeatures: available,
	}
}

// TierInfo provides a read-only snapshot of tier configuration
type TierInfo struct {
	Tier              string    `json:"tier"`
	Valid             bool      `json:"valid"`
	License           string    `json:"license,omitempty"`
	ValidatedAt       time.Time `json:"validated_at,omitempty"`
	AvailableFeatures []string  `json:"available_features"`
}

// MarshalJSON implements custom JSON marshaling for TierInfo
func (i TierInfo) MarshalJSON() ([]byte, error) {
	type Alias TierInfo
	return json.Marshal(&struct {
		*Alias
		ValidatedAt string `json:"validated_at,omitempty"`
	}{
		Alias:       (*Alias)(&i),
		ValidatedAt: i.ValidatedAt.Format(time.RFC3339),
	})
}

// ═══════════════════════════════════════════════════════════════════════════════
// Global Singleton Management
// ═══════════════════════════════════════════════════════════════════════════════

var (
	globalManager     *Manager
	globalManagerOnce sync.Once
	globalMu          sync.RWMutex
)

// Global returns the global tier manager instance.
// This is initialized lazily from environment variables.
// Wire in Ed25519 verification by calling SetGlobal(NewFromEnvironment(WithLicenseVerifier(licensing.VerifyLicenseKey)))
// from cmd/azath's main init path.
func Global() *Manager {
	globalManagerOnce.Do(func() {
		globalManager = NewFromEnvironment()
	})
	return globalManager
}

// SetGlobal sets a custom global tier manager (useful for testing)
func SetGlobal(m *Manager) {
	globalMu.Lock()
	defer globalMu.Unlock()
	globalManager = m
	globalManagerOnce = sync.Once{}
}

// ResetGlobal resets the global tier manager (primarily for testing)
func ResetGlobal() {
	globalMu.Lock()
	defer globalMu.Unlock()
	globalManager = nil
	globalManagerOnce = sync.Once{}
}

// WithGlobal executes a function with a temporary global manager
// Restores the original manager after execution
func WithGlobal(temp *Manager, fn func()) {
	globalMu.Lock()
	old := globalManager
	globalManager = temp
	globalManagerOnce = sync.Once{}
	globalMu.Unlock()

	defer func() {
		globalMu.Lock()
		globalManager = old
		globalManagerOnce = sync.Once{}
		globalMu.Unlock()
	}()

	fn()
}
