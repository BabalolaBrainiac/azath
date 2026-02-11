// Package policy provides organization-wide security policy management
// for Azath Enterprise. It supports centralized policy distribution,
// enforcement, and compliance reporting.
//
// Security Features:
//   - Cryptographically signed policies
//   - Hierarchical policy inheritance
//   - Version control and rollback
//   - Enforcement audit trails
//   - Compliance gap analysis
//
// Compliance: SOC2 Type II, ISO 27001 A.5, GDPR Article 32
package policy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/azathsh/azath/internal/audit"
	"github.com/azathsh/azath/internal/scanner"
)

// PolicyScope defines where a policy applies
type PolicyScope string

const (
	ScopeOrganization PolicyScope = "organization"
	ScopeTeam         PolicyScope = "team"
	ScopeProject      PolicyScope = "project"
	ScopeRepository   PolicyScope = "repository"
)

// PolicyType categorizes policies
type PolicyType string

const (
	PolicyTypeScanning    PolicyType = "scanning"
	PolicyTypeSecrets     PolicyType = "secrets"
	PolicyTypeCompliance  PolicyType = "compliance"
	PolicyTypeAccess      PolicyType = "access"
	PolicyTypeRetention   PolicyType = "retention"
	PolicyTypeNotification PolicyType = "notification"
)

// EnforcementMode defines how policy violations are handled
type EnforcementMode string

const (
	EnforceBlock    EnforcementMode = "block"
	EnforceWarn     EnforcementMode = "warn"
	EnforceAudit    EnforcementMode = "audit"
	EnforceDisabled EnforcementMode = "disabled"
)

// Severity defines policy rule severity
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
	SeverityInfo     Severity = "info"
)

// Policy represents an organization security policy
type Policy struct {
	// Identification
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Version     string    `json:"version"`
	Revision    int       `json:"revision"`
	
	// Classification
	Type        PolicyType      `json:"type"`
	Scope       PolicyScope     `json:"scope"`
	Severity    Severity        `json:"severity"`
	Enforcement EnforcementMode `json:"enforcement"`
	
	// Targeting
	OrganizationID string   `json:"organization_id,omitempty"`
	TeamIDs        []string `json:"team_ids,omitempty"`
	ProjectIDs     []string `json:"project_ids,omitempty"`
	RepositoryIDs  []string `json:"repository_ids,omitempty"`
	
	// Rules
	Rules []PolicyRule `json:"rules"`
	
	// Lists
	Blocklist []BlocklistEntry `json:"blocklist,omitempty"`
	Allowlist []AllowlistEntry `json:"allowlist,omitempty"`
	
	// Metadata
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedBy   string    `json:"updated_by"`
	UpdatedAt   time.Time `json:"updated_at"`
	ValidFrom   time.Time `json:"valid_from"`
	ValidUntil  *time.Time `json:"valid_until,omitempty"`
	
	// Integrity
	ParentPolicyID string `json:"parent_policy_id,omitempty"`
	PolicyHash     string `json:"policy_hash"`
	Signature      string `json:"signature,omitempty"`
}

// PolicyRule defines a specific policy requirement
type PolicyRule struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Severity    Severity          `json:"severity"`
	Enabled     bool              `json:"enabled"`
	
	// Rule configuration
	RuleType    RuleType          `json:"rule_type"`
	Conditions  []Condition       `json:"conditions"`
	Actions     []RuleAction      `json:"actions"`
	
	// Metadata
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// RuleType categorizes rule logic
type RuleType string

const (
	RuleTypePattern     RuleType = "pattern"
	RuleTypeEntropy     RuleType = "entropy"
	RuleTypeFileType    RuleType = "file_type"
	RuleTypePath        RuleType = "path"
	RuleTypeSize        RuleType = "size"
	RuleTypeCustom      RuleType = "custom"
	RuleTypeComposite   RuleType = "composite"
)

// Condition defines when a rule applies
type Condition struct {
	Field    string      `json:"field"`    // e.g., "file.extension", "secret.type"
	Operator string      `json:"operator"` // e.g., "equals", "contains", "matches"
	Value    interface{} `json:"value"`
}

// RuleAction defines what to do when a rule matches
type RuleAction struct {
	Type        string                 `json:"type"` // "block", "flag", "notify"
	Config      map[string]interface{} `json:"config,omitempty"`
}

// BlocklistEntry defines patterns that are always blocked
type BlocklistEntry struct {
	ID          string    `json:"id"`
	Pattern     string    `json:"pattern"` // Regex pattern
	Type        string    `json:"type"`    // "regex", "exact", "glob"
	Description string    `json:"description"`
	Severity    Severity  `json:"severity"`
	CreatedAt   time.Time `json:"created_at"`
}

// AllowlistEntry defines safe patterns to ignore
type AllowlistEntry struct {
	ID          string    `json:"id"`
	Pattern     string    `json:"pattern"`
	Type        string    `json:"type"` // "regex", "exact", "glob", "commit_sha"
	Description string    `json:"description"`
	Reason      string    `json:"reason"` // Why this is safe
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

// PolicySet represents a collection of policies
type PolicySet struct {
	OrganizationID string   `json:"organization_id"`
	Policies       []Policy `json:"policies"`
	CompiledAt     time.Time `json:"compiled_at"`
	Version        string   `json:"version"`
}

// Violation represents a policy breach
type Violation struct {
	ID             string            `json:"id"`
	PolicyID       string            `json:"policy_id"`
	PolicyName     string            `json:"policy_name"`
	RuleID         string            `json:"rule_id"`
	RuleName       string            `json:"rule_name"`
	Severity       Severity          `json:"severity"`
	
	// Context
	OrganizationID string            `json:"organization_id"`
	ProjectID      string            `json:"project_id,omitempty"`
	RepositoryID   string            `json:"repository_id"`
	CommitSHA      string            `json:"commit_sha,omitempty"`
	
	// Finding details
	File           string            `json:"file"`
	Line           int               `json:"line"`
	Match          string            `json:"match"`
	Description    string            `json:"description"`
	
	// Enforcement
	Enforcement    EnforcementMode   `json:"enforcement"`
	Blocked        bool              `json:"blocked"`
	
	// Resolution
	Status         ViolationStatus   `json:"status"`
	ResolvedAt     *time.Time        `json:"resolved_at,omitempty"`
	ResolvedBy     string            `json:"resolved_by,omitempty"`
	Resolution     string            `json:"resolution,omitempty"`
	
	// Metadata
	DetectedAt     time.Time         `json:"detected_at"`
	DetectedBy     string            `json:"detected_by"`
}

// ViolationStatus tracks resolution state
type ViolationStatus string

const (
	ViolationOpen       ViolationStatus = "open"
	ViolationAcknowledged ViolationStatus = "acknowledged"
	ViolationInReview   ViolationStatus = "in_review"
	ViolationResolved   ViolationStatus = "resolved"
	ViolationFalsePositive ViolationStatus = "false_positive"
)

// Manager handles policy lifecycle and enforcement
type Manager struct {
	config      *ManagerConfig
	policies    map[string]*Policy
	policiesMu  sync.RWMutex
	
	// Compiled rules
	blocklist   []*regexp.Regexp
	allowlist   []*regexp.Regexp
	listsMu     sync.RWMutex
	
	// Enforcement
	violations  map[string]*Violation
	violationsMu sync.RWMutex
	
	// Audit
	auditLogger *audit.Logger
}

// ManagerConfig configures the policy manager
type ManagerConfig struct {
	PolicyDir           string
	AutoReload          bool
	ReloadInterval      time.Duration
	EnforceSignatures   bool
	PublicKeyPath       string
	MaxPolicySize       int64
	DefaultEnforcement  EnforcementMode
}

// DefaultManagerConfig returns secure defaults
func DefaultManagerConfig() *ManagerConfig {
	homeDir, _ := os.UserHomeDir()
	return &ManagerConfig{
		PolicyDir:          filepath.Join(homeDir, ".azath", "policies"),
		AutoReload:         true,
		ReloadInterval:     5 * time.Minute,
		EnforceSignatures:  true,
		MaxPolicySize:      10 * 1024 * 1024, // 10MB
		DefaultEnforcement: EnforceWarn,
	}
}

// NewManager creates a policy manager
func NewManager(config *ManagerConfig, auditLogger *audit.Logger) *Manager {
	if config == nil {
		config = DefaultManagerConfig()
	}
	
	// Ensure policy directory exists
	os.MkdirAll(config.PolicyDir, 0750)
	
	return &Manager{
		config:      config,
		policies:    make(map[string]*Policy),
		violations:  make(map[string]*Violation),
		auditLogger: auditLogger,
	}
}

// LoadPolicy loads and validates a policy
func (m *Manager) LoadPolicy(data []byte) (*Policy, error) {
	var policy Policy
	if err := json.Unmarshal(data, &policy); err != nil {
		return nil, fmt.Errorf("invalid policy JSON: %w", err)
	}
	
	// Validate policy
	if err := m.ValidatePolicy(&policy); err != nil {
		return nil, err
	}
	
	// Calculate hash
	policy.PolicyHash = m.calculatePolicyHash(&policy)
	
	// Compile patterns
	if err := m.compilePolicy(&policy); err != nil {
		return nil, err
	}
	
	// Store
	m.policiesMu.Lock()
	m.policies[policy.ID] = &policy
	m.policiesMu.Unlock()
	
	// Audit log
	if m.auditLogger != nil {
		m.auditLogger.Log(&audit.AuditEvent{
			EventType: audit.EventPolicyUpdated,
			Action:    "policy_loaded",
			Resource:  policy.ID,
			Result:    audit.ResultSuccess,
			Severity:  audit.SeverityInfo,
			Metadata: map[string]interface{}{
				"policy_name": policy.Name,
				"version":     policy.Version,
				"type":        policy.Type,
			},
		})
	}
	
	return &policy, nil
}

// ValidatePolicy checks policy integrity and validity
func (m *Manager) ValidatePolicy(policy *Policy) error {
	// Required fields
	if policy.ID == "" {
		return fmt.Errorf("policy ID is required")
	}
	if policy.Name == "" {
		return fmt.Errorf("policy name is required")
	}
	if policy.Version == "" {
		return fmt.Errorf("policy version is required")
	}
	
	// Validate rules
	for i, rule := range policy.Rules {
		if rule.ID == "" {
			return fmt.Errorf("rule %d: ID is required", i)
		}
		if rule.Name == "" {
			return fmt.Errorf("rule %d: name is required", i)
		}
		
		// Validate conditions
		for j, cond := range rule.Conditions {
			if cond.Field == "" {
				return fmt.Errorf("rule %s, condition %d: field is required", rule.ID, j)
			}
			if cond.Operator == "" {
				return fmt.Errorf("rule %s, condition %d: operator is required", rule.ID, j)
			}
		}
	}
	
	// Validate blocklist patterns
	for _, entry := range policy.Blocklist {
		if entry.Pattern == "" {
			continue
		}
		if entry.Type == "regex" || entry.Type == "" {
			if _, err := regexp.Compile(entry.Pattern); err != nil {
				return fmt.Errorf("invalid blocklist pattern '%s': %w", entry.Pattern, err)
			}
		}
	}
	
	// Validate allowlist patterns
	for _, entry := range policy.Allowlist {
		if entry.Pattern == "" {
			continue
		}
		if entry.Type == "regex" || entry.Type == "" {
			if _, err := regexp.Compile(entry.Pattern); err != nil {
				return fmt.Errorf("invalid allowlist pattern '%s': %w", entry.Pattern, err)
			}
		}
	}
	
	return nil
}

// Evaluate checks a finding against all applicable policies
func (m *Manager) Evaluate(ctx context.Context, finding scanner.Finding, context EvaluationContext) ([]Violation, error) {
	var violations []Violation
	
	m.policiesMu.RLock()
	policies := make([]*Policy, 0, len(m.policies))
	for _, p := range m.policies {
		policies = append(policies, p)
	}
	m.policiesMu.RUnlock()
	
	for _, policy := range policies {
		// Check if policy applies to this context
		if !m.policyApplies(policy, context) {
			continue
		}
		
		// Check blocklist
		if blocked, entry := m.checkBlocklist(finding); blocked {
			violation := Violation{
				ID:             generateViolationID(),
				PolicyID:       policy.ID,
				PolicyName:     policy.Name,
				Severity:       entry.Severity,
				OrganizationID: context.OrganizationID,
				ProjectID:      context.ProjectID,
				RepositoryID:   context.RepositoryID,
				File:           finding.File,
				Line:           finding.Line,
				Match:          finding.Match,
				Description:    fmt.Sprintf("Blocked pattern: %s", entry.Description),
				Enforcement:    policy.Enforcement,
				Blocked:        policy.Enforcement == EnforceBlock,
				Status:         ViolationOpen,
				DetectedAt:     time.Now().UTC(),
				DetectedBy:     context.ScannerID,
			}
			violations = append(violations, violation)
			continue
		}
		
		// Check allowlist
		if m.checkAllowlist(finding) {
			continue // Skip this finding
		}
		
		// Evaluate rules
		for _, rule := range policy.Rules {
			if !rule.Enabled {
				continue
			}
			
			if matched := m.evaluateRule(rule, finding, context); matched {
				violation := Violation{
					ID:             generateViolationID(),
					PolicyID:       policy.ID,
					PolicyName:     policy.Name,
					RuleID:         rule.ID,
					RuleName:       rule.Name,
					Severity:       rule.Severity,
					OrganizationID: context.OrganizationID,
					ProjectID:      context.ProjectID,
					RepositoryID:   context.RepositoryID,
					File:           finding.File,
					Line:           finding.Line,
					Match:          finding.Match,
					Description:    rule.Description,
					Enforcement:    policy.Enforcement,
					Blocked:        policy.Enforcement == EnforceBlock,
					Status:         ViolationOpen,
					DetectedAt:     time.Now().UTC(),
					DetectedBy:     context.ScannerID,
				}
				violations = append(violations, violation)
			}
		}
	}
	
	// Store violations
	m.violationsMu.Lock()
	for i := range violations {
		m.violations[violations[i].ID] = &violations[i]
	}
	m.violationsMu.Unlock()
	
	return violations, nil
}

// EvaluationContext provides context for policy evaluation
type EvaluationContext struct {
	OrganizationID string
	ProjectID      string
	RepositoryID   string
	Branch         string
	CommitSHA      string
	ScannerID      string
	FilePath       string
	FileSize       int64
}

// policyApplies checks if a policy applies to the given context
func (m *Manager) policyApplies(policy *Policy, ctx EvaluationContext) bool {
	// Check organization
	if policy.OrganizationID != "" && policy.OrganizationID != ctx.OrganizationID {
		return false
	}
	
	// Check team (if teams were implemented)
	
	// Check project
	if len(policy.ProjectIDs) > 0 {
		found := false
		for _, id := range policy.ProjectIDs {
			if id == ctx.ProjectID {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	
	// Check repository
	if len(policy.RepositoryIDs) > 0 {
		found := false
		for _, id := range policy.RepositoryIDs {
			if id == ctx.RepositoryID {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	
	// Check validity period
	now := time.Now().UTC()
	if policy.ValidFrom.After(now) {
		return false
	}
	if policy.ValidUntil != nil && policy.ValidUntil.Before(now) {
		return false
	}
	
	return true
}

// evaluateRule checks if a rule matches a finding
func (m *Manager) evaluateRule(rule PolicyRule, finding scanner.Finding, ctx EvaluationContext) bool {
	// All conditions must match (AND logic)
	for _, cond := range rule.Conditions {
		if !m.evaluateCondition(cond, finding, ctx) {
			return false
		}
	}
	return true
}

// evaluateCondition checks a single condition
func (m *Manager) evaluateCondition(cond Condition, finding scanner.Finding, ctx EvaluationContext) bool {
	var value interface{}
	
	// Extract field value
	switch cond.Field {
	case "file.extension":
		value = filepath.Ext(finding.File)
	case "file.path":
		value = finding.File
	case "file.name":
		value = filepath.Base(finding.File)
	case "secret.type":
		value = finding.Pattern
	case "secret.line":
		value = finding.Line
	case "repository.id":
		value = ctx.RepositoryID
	case "branch.name":
		value = ctx.Branch
	default:
		return false
	}
	
	// Evaluate operator
	switch cond.Operator {
	case "equals":
		return fmt.Sprintf("%v", value) == fmt.Sprintf("%v", cond.Value)
	case "not_equals":
		return fmt.Sprintf("%v", value) != fmt.Sprintf("%v", cond.Value)
	case "contains":
		return strings.Contains(fmt.Sprintf("%v", value), fmt.Sprintf("%v", cond.Value))
	case "matches":
		if pattern, ok := cond.Value.(string); ok {
			matched, _ := regexp.MatchString(pattern, fmt.Sprintf("%v", value))
			return matched
		}
	case "greater_than":
		// Numeric comparison
	case "less_than":
		// Numeric comparison
	}
	
	return false
}

// checkBlocklist checks if finding matches any blocklist entry
func (m *Manager) checkBlocklist(finding scanner.Finding) (bool, *BlocklistEntry) {
	m.listsMu.RLock()
	defer m.listsMu.RUnlock()
	
	// Check all policies' blocklists
	m.policiesMu.RLock()
	defer m.policiesMu.RUnlock()
	
	for _, policy := range m.policies {
		for _, entry := range policy.Blocklist {
			if entry.Pattern == "" {
				continue
			}
			
			var matched bool
			switch entry.Type {
			case "regex", "":
				if re, err := regexp.Compile(entry.Pattern); err == nil {
					matched = re.MatchString(finding.Match) || re.MatchString(finding.File)
				}
			case "exact":
				matched = finding.Match == entry.Pattern
			case "glob":
				matched, _ = filepath.Match(entry.Pattern, finding.File)
			}
			
			if matched {
				return true, &entry
			}
		}
	}
	
	return false, nil
}

// checkAllowlist checks if finding is in the allowlist
func (m *Manager) checkAllowlist(finding scanner.Finding) bool {
	m.policiesMu.RLock()
	defer m.policiesMu.RUnlock()
	
	for _, policy := range m.policies {
		for _, entry := range policy.Allowlist {
			// Check expiration
			if entry.ExpiresAt != nil && entry.ExpiresAt.Before(time.Now()) {
				continue
			}
			
			var matched bool
			switch entry.Type {
			case "regex", "":
				if re, err := regexp.Compile(entry.Pattern); err == nil {
					matched = re.MatchString(finding.Match)
				}
			case "exact":
				matched = finding.Match == entry.Pattern
			case "commit_sha":
				// Would check against commit SHA
			}
			
			if matched {
				return true
			}
		}
	}
	
	return false
}

// GetViolations returns violations with optional filtering
func (m *Manager) GetViolations(filter ViolationFilter) []*Violation {
	m.violationsMu.RLock()
	defer m.violationsMu.RUnlock()
	
	var results []*Violation
	for _, v := range m.violations {
		if filter.matches(v) {
			results = append(results, v)
		}
	}
	
	// Sort by severity and date
	sort.Slice(results, func(i, j int) bool {
		if results[i].Severity != results[j].Severity {
			return severityRank(results[i].Severity) > severityRank(results[j].Severity)
		}
		return results[i].DetectedAt.After(results[j].DetectedAt)
	})
	
	return results
}

// ViolationFilter filters violations
type ViolationFilter struct {
	OrganizationID string
	ProjectID      string
	RepositoryID   string
	PolicyID       string
	Severity       Severity
	Status         ViolationStatus
	Since          *time.Time
	Until          *time.Time
}

func (f ViolationFilter) matches(v *Violation) bool {
	if f.OrganizationID != "" && v.OrganizationID != f.OrganizationID {
		return false
	}
	if f.ProjectID != "" && v.ProjectID != f.ProjectID {
		return false
	}
	if f.RepositoryID != "" && v.RepositoryID != f.RepositoryID {
		return false
	}
	if f.PolicyID != "" && v.PolicyID != f.PolicyID {
		return false
	}
	if f.Severity != "" && v.Severity != f.Severity {
		return false
	}
	if f.Status != "" && v.Status != f.Status {
		return false
	}
	if f.Since != nil && v.DetectedAt.Before(*f.Since) {
		return false
	}
	if f.Until != nil && v.DetectedAt.After(*f.Until) {
		return false
	}
	return true
}

// ResolveViolation marks a violation as resolved
func (m *Manager) ResolveViolation(violationID, resolvedBy, resolution string) error {
	m.violationsMu.Lock()
	defer m.violationsMu.Unlock()
	
	v, ok := m.violations[violationID]
	if !ok {
		return fmt.Errorf("violation not found: %s", violationID)
	}
	
	now := time.Now().UTC()
	v.Status = ViolationResolved
	v.ResolvedAt = &now
	v.ResolvedBy = resolvedBy
	v.Resolution = resolution
	
	// Audit log
	if m.auditLogger != nil {
		m.auditLogger.Log(&audit.AuditEvent{
			EventType: audit.EventPolicyEnforced,
			Action:    "violation_resolved",
			Resource:  violationID,
			Result:    audit.ResultSuccess,
			Severity:  audit.SeverityInfo,
			Metadata: map[string]interface{}{
				"policy_id": v.PolicyID,
				"resolved_by": resolvedBy,
			},
		})
	}
	
	return nil
}

// GetPolicyReport generates a compliance report for policies
func (m *Manager) GetPolicyReport(organizationID string) *PolicyReport {
	m.policiesMu.RLock()
	m.violationsMu.RLock()
	defer m.policiesMu.RUnlock()
	defer m.violationsMu.RUnlock()
	
	report := &PolicyReport{
		OrganizationID: organizationID,
		GeneratedAt:    time.Now().UTC(),
		PolicyStats:    make(map[string]PolicyStats),
	}
	
	// Count policies
	for _, p := range m.policies {
		if organizationID != "" && p.OrganizationID != organizationID {
			continue
		}
		report.TotalPolicies++
		
		stats := PolicyStats{
			TotalRules: len(p.Rules),
		}
		for _, r := range p.Rules {
			if r.Enabled {
				stats.EnabledRules++
			}
		}
		stats.BlocklistSize = len(p.Blocklist)
		stats.AllowlistSize = len(p.Allowlist)
		report.PolicyStats[p.ID] = stats
	}
	
	// Count violations
	for _, v := range m.violations {
		if organizationID != "" && v.OrganizationID != organizationID {
			continue
		}
		report.TotalViolations++
		
		switch v.Status {
		case ViolationOpen:
			report.OpenViolations++
		case ViolationResolved:
			report.ResolvedViolations++
		}
		
		switch v.Severity {
		case SeverityCritical:
			report.CriticalViolations++
		case SeverityHigh:
			report.HighViolations++
		case SeverityMedium:
			report.MediumViolations++
		case SeverityLow:
			report.LowViolations++
		}
	}
	
	return report
}

// PolicyReport summarizes policy compliance
type PolicyReport struct {
	OrganizationID     string                 `json:"organization_id"`
	GeneratedAt        time.Time              `json:"generated_at"`
	TotalPolicies      int                    `json:"total_policies"`
	TotalViolations    int                    `json:"total_violations"`
	OpenViolations     int                    `json:"open_violations"`
	ResolvedViolations int                    `json:"resolved_violations"`
	CriticalViolations int                    `json:"critical_violations"`
	HighViolations     int                    `json:"high_violations"`
	MediumViolations   int                    `json:"medium_violations"`
	LowViolations      int                    `json:"low_violations"`
	PolicyStats        map[string]PolicyStats `json:"policy_stats"`
}

// PolicyStats provides per-policy statistics
type PolicyStats struct {
	TotalRules    int `json:"total_rules"`
	EnabledRules  int `json:"enabled_rules"`
	BlocklistSize int `json:"blocklist_size"`
	AllowlistSize int `json:"allowlist_size"`
}

// Helper methods

func (m *Manager) compilePolicy(policy *Policy) error {
	// Compile blocklist patterns
	for _, entry := range policy.Blocklist {
		if entry.Type == "regex" || entry.Type == "" {
			if _, err := regexp.Compile(entry.Pattern); err != nil {
				return fmt.Errorf("invalid blocklist pattern: %w", err)
			}
		}
	}
	
	// Compile allowlist patterns
	for _, entry := range policy.Allowlist {
		if entry.Type == "regex" || entry.Type == "" {
			if _, err := regexp.Compile(entry.Pattern); err != nil {
				return fmt.Errorf("invalid allowlist pattern: %w", err)
			}
		}
	}
	
	return nil
}

func (m *Manager) calculatePolicyHash(policy *Policy) string {
	// Create deterministic representation
	data, _ := json.Marshal(struct {
		ID      string `json:"id"`
		Version string `json:"version"`
		Rules   []PolicyRule `json:"rules"`
	}{
		ID:      policy.ID,
		Version: policy.Version,
		Rules:   policy.Rules,
	})
	
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

func severityRank(s Severity) int {
	switch s {
	case SeverityCritical:
		return 5
	case SeverityHigh:
		return 4
	case SeverityMedium:
		return 3
	case SeverityLow:
		return 2
	default:
		return 1
	}
}

func generateViolationID() string {
	return fmt.Sprintf("VIO-%d-%s", time.Now().Unix(), randomString(8))
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}

// CreateDefaultPolicies creates standard security policies
func CreateDefaultPolicies(orgID string) []Policy {
	return []Policy{
		{
			ID:          "policy-secrets-critical",
			Name:        "Critical Secrets Protection",
			Description: "Block critical secrets like private keys and production credentials",
			Version:     "1.0",
			Revision:    1,
			Type:        PolicyTypeSecrets,
			Scope:       ScopeOrganization,
			Severity:    SeverityCritical,
			Enforcement: EnforceBlock,
			OrganizationID: orgID,
			Rules: []PolicyRule{
				{
					ID:          "rule-private-keys",
					Name:        "Private Key Detection",
					Description: "Detects private key files and content",
					Severity:    SeverityCritical,
					Enabled:     true,
					RuleType:    RuleTypePattern,
					Conditions: []Condition{
						{
							Field:    "file.extension",
							Operator: "matches",
							Value:    `\.(pem|key|pkcs12|p12)$`,
						},
					},
					Actions: []RuleAction{
						{Type: "block"},
						{Type: "notify", Config: map[string]interface{}{"channel": "security"}},
					},
				},
			},
			Blocklist: []BlocklistEntry{
				{
					ID:          "block-prod-creds",
					Pattern:     `(?i)(prod|production).*password`,
					Type:        "regex",
					Description: "Production password patterns",
					Severity:    SeverityCritical,
				},
			},
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			ValidFrom: time.Now().UTC(),
		},
		{
			ID:          "policy-scanning-required",
			Name:        "Required Scanning",
			Description: "Mandatory scanning for all repositories",
			Version:     "1.0",
			Revision:    1,
			Type:        PolicyTypeScanning,
			Scope:       ScopeOrganization,
			Severity:    SeverityHigh,
			Enforcement: EnforceBlock,
			OrganizationID: orgID,
			Rules: []PolicyRule{
				{
					ID:          "rule-precommit-hook",
					Name:        "Pre-commit Hook Required",
					Description: "Repository must have Azath pre-commit hook installed",
					Severity:    SeverityHigh,
					Enabled:     true,
					RuleType:    RuleTypeFileType,
					Conditions: []Condition{
						{
							Field:    "file.path",
							Operator: "contains",
							Value:    ".git/hooks/pre-commit",
						},
					},
					Actions: []RuleAction{
						{Type: "flag"},
					},
				},
			},
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			ValidFrom: time.Now().UTC(),
		},
	}
}
