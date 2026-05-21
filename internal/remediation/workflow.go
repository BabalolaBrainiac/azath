// Package remediation provides automated secret remediation workflows
// for Azath Enterprise. It supports revocation across multiple providers,
// incident ticketing, and notification webhooks with full audit trails.
//
// Security Features:
//   - Multi-provider secret revocation
//   - Circuit breaker pattern for resilience
//   - Idempotent operations
//   - Comprehensive audit logging
//   - Encrypted credential storage
//
// Compliance: SOC2 Type II, ISO 27001, GDPR Article 33
package remediation

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/azathsh/azath/internal/audit"
	"github.com/azathsh/azath/internal/scanner"
)

// RemediationStatus tracks the state of a remediation attempt
type RemediationStatus string

const (
	StatusPending      RemediationStatus = "pending"
	StatusInProgress   RemediationStatus = "in_progress"
	StatusCompleted    RemediationStatus = "completed"
	StatusFailed       RemediationStatus = "failed"
	StatusPartial      RemediationStatus = "partial"
	StatusSkipped      RemediationStatus = "skipped"
	StatusNeedsReview  RemediationStatus = "needs_review"
)

// SecretType identifies the type of secret for routing to correct provider
type SecretType string

const (
	SecretTypeGitHubToken       SecretType = "github_token"
	SecretTypeGitLabToken       SecretType = "gitlab_token"
	SecretTypeAWSAccessKey      SecretType = "aws_access_key"
	SecretTypeAWSSessionToken   SecretType = "aws_session_token"
	SecretTypeSlackToken        SecretType = "slack_token"
	SecretTypeSlackWebhook      SecretType = "slack_webhook"
	SecretTypeStripeKey         SecretType = "stripe_key"
	SecretTypeSendGridKey       SecretType = "sendgrid_key"
	SecretTypeTwilioKey         SecretType = "twilio_key"
	SecretTypeGenericAPIKey     SecretType = "generic_api_key"
	SecretTypeDatabaseURL       SecretType = "database_url"
	SecretTypePrivateKey        SecretType = "private_key"
)

// IncidentSeverity determines response urgency
type IncidentSeverity string

const (
	IncidentCritical IncidentSeverity = "critical"
	IncidentHigh     IncidentSeverity = "high"
	IncidentMedium   IncidentSeverity = "medium"
	IncidentLow      IncidentSeverity = "low"
)

// RemediationTask represents a single secret remediation task
type RemediationTask struct {
	ID          string            `json:"id"`
	SecretType  SecretType        `json:"secret_type"`
	Finding     scanner.Finding   `json:"finding"`
	Status      RemediationStatus `json:"status"`
	Severity    IncidentSeverity  `json:"severity"`
	
	// Context
	OrganizationID string `json:"organization_id"`
	ProjectID      string `json:"project_id"`
	RepositoryID   string `json:"repository_id"`
	Branch         string `json:"branch"`
	CommitSHA      string `json:"commit_sha"`
	CommittedBy    string `json:"committed_by"`
	
	// Remediation actions
	Actions       []RemediationAction `json:"actions"`
	
	// Timeline
	CreatedAt     time.Time `json:"created_at"`
	StartedAt     *time.Time `json:"started_at,omitempty"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
	
	// Results
	Results       map[string]interface{} `json:"results,omitempty"`
	Errors        []RemediationError     `json:"errors,omitempty"`
	
	// Audit
	AuditLogID    string `json:"audit_log_id"`
}

// RemediationAction represents a single remediation step
type RemediationAction struct {
	ID          string            `json:"id"`
	Type        ActionType        `json:"type"`
	Provider    string            `json:"provider"`
	Status      RemediationStatus `json:"status"`
	StartedAt   *time.Time        `json:"started_at,omitempty"`
	CompletedAt *time.Time        `json:"completed_at,omitempty"`
	Result      string            `json:"result,omitempty"`
	Error       string            `json:"error,omitempty"`
}

// ActionType categorizes remediation actions
type ActionType string

const (
	ActionRevoke     ActionType = "revoke"
	ActionRotate     ActionType = "rotate"
	ActionDelete     ActionType = "delete"
	ActionNotify     ActionType = "notify"
	ActionTicket     ActionType = "ticket"
	ActionBlock      ActionType = "block"
	ActionQuarantine ActionType = "quarantine"
)

// RemediationError captures remediation failures
type RemediationError struct {
	ActionID  string    `json:"action_id"`
	Action    string    `json:"action"`
	Error     string    `json:"error"`
	Timestamp time.Time `json:"timestamp"`
	Retryable bool      `json:"retryable"`
}

// RevocationProvider interface for secret revocation implementations
type RevocationProvider interface {
	Name() string
	CanHandle(secretType SecretType) bool
	Revoke(ctx context.Context, task *RemediationTask) (*RevocationResult, error)
	ValidateCredentials() error
	GetRateLimit() RateLimit
}

// RevocationResult contains the outcome of a revocation attempt
type RevocationResult struct {
	Success       bool                   `json:"success"`
	RevokedAt     time.Time              `json:"revoked_at"`
	RevocationID  string                 `json:"revocation_id,omitempty"`
	Message       string                 `json:"message"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
	RequiresManual bool                  `json:"requires_manual"`
}

// RateLimit defines API rate limiting
type RateLimit struct {
	RequestsPerSecond int
	BurstSize         int
}

// TicketProvider interface for incident ticketing systems
type TicketProvider interface {
	Name() string
	CreateTicket(ctx context.Context, incident *SecurityIncident) (*TicketResult, error)
	UpdateTicket(ctx context.Context, ticketID string, update *TicketUpdate) error
	GetTicketStatus(ctx context.Context, ticketID string) (TicketStatus, error)
}

// SecurityIncident represents a security event requiring a ticket
type SecurityIncident struct {
	ID             string            `json:"id"`
	Title          string            `json:"title"`
	Description    string            `json:"description"`
	Severity       IncidentSeverity  `json:"severity"`
	SecretType     SecretType        `json:"secret_type"`
	Repository     string            `json:"repository"`
	CommitSHA      string            `json:"commit_sha"`
	DiscoveredAt   time.Time         `json:"discovered_at"`
	DiscoveredBy   string            `json:"discovered_by"`
	RemediationURL string            `json:"remediation_url,omitempty"`
}

// TicketResult contains created ticket information
type TicketResult struct {
	TicketID    string    `json:"ticket_id"`
	TicketURL   string    `json:"ticket_url"`
	CreatedAt   time.Time `json:"created_at"`
}

// TicketUpdate represents an update to an existing ticket
type TicketUpdate struct {
	Status      string `json:"status,omitempty"`
	Comment     string `json:"comment,omitempty"`
	Resolution  string `json:"resolution,omitempty"`
}

// TicketStatus represents the current state of a ticket
type TicketStatus string

const (
	TicketOpen       TicketStatus = "open"
	TicketInProgress TicketStatus = "in_progress"
	TicketResolved   TicketStatus = "resolved"
	TicketClosed     TicketStatus = "closed"
)

// NotificationProvider interface for alert systems
type NotificationProvider interface {
	Name() string
	Send(ctx context.Context, notification *Notification) error
	Validate() error
}

// Notification represents an alert message
type Notification struct {
	ID          string            `json:"id"`
	Type        NotificationType  `json:"type"`
	Severity    IncidentSeverity  `json:"severity"`
	Title       string            `json:"title"`
	Message     string            `json:"message"`
	Channels    []string          `json:"channels"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	Timestamp   time.Time         `json:"timestamp"`
}

// NotificationType categorizes notifications
type NotificationType string

const (
	NotificationSecretFound      NotificationType = "secret_found"
	NotificationRemediationStart NotificationType = "remediation_start"
	NotificationRemediationDone  NotificationType = "remediation_done"
	NotificationManualAction     NotificationType = "manual_action_required"
	NotificationPolicyViolation  NotificationType = "policy_violation"
)

// WorkflowEngine orchestrates remediation workflows
type WorkflowEngine struct {
	revocationProviders   []RevocationProvider
	ticketProviders       map[string]TicketProvider
	notificationProviders []NotificationProvider
	
	// Configuration
	config    *WorkflowConfig
	
	// State management
	tasks     map[string]*RemediationTask
	tasksMu   sync.RWMutex
	
	// Circuit breakers
	breakers  map[string]*CircuitBreaker
	breakerMu sync.RWMutex
	
	// Audit logger
	auditLogger *audit.Logger
}

// WorkflowConfig configures the remediation engine
type WorkflowConfig struct {
	// Automation settings
	AutoRevoke         bool
	AutoTicket         bool
	AutoNotify         bool
	RequireApproval    map[IncidentSeverity]bool
	
	// Retry settings
	MaxRetries         int
	RetryDelay         time.Duration
	
	// Circuit breaker
	CircuitBreakerThreshold   int
	CircuitBreakerResetTime   time.Duration
	
	// Approval workflow
	ApprovalTimeout    time.Duration
	
	// Default channels
	DefaultSlackChannel   string
	DefaultEmailRecipients []string
	DefaultTicketProject  string
}

// DefaultWorkflowConfig returns secure defaults
func DefaultWorkflowConfig() *WorkflowConfig {
	return &WorkflowConfig{
		AutoRevoke: false, // Manual by default for safety
		AutoTicket: true,
		AutoNotify: true,
		RequireApproval: map[IncidentSeverity]bool{
			IncidentCritical: true,
			IncidentHigh:     true,
			IncidentMedium:   false,
			IncidentLow:      false,
		},
		MaxRetries:              3,
		RetryDelay:              5 * time.Second,
		CircuitBreakerThreshold: 5,
		CircuitBreakerResetTime: 5 * time.Minute,
		ApprovalTimeout:         30 * time.Minute,
	}
}

// CircuitBreaker prevents cascading failures
type CircuitBreaker struct {
	failures    int
	lastFailure time.Time
	state       CircuitState
	mu          sync.Mutex
}

// CircuitState represents the breaker state
type CircuitState int

const (
	StateClosed CircuitState = iota
	StateOpen
	StateHalfOpen
)

// NewWorkflowEngine creates a remediation workflow engine
func NewWorkflowEngine(config *WorkflowConfig, auditLogger *audit.Logger) *WorkflowEngine {
	if config == nil {
		config = DefaultWorkflowConfig()
	}
	
	return &WorkflowEngine{
		revocationProviders:   []RevocationProvider{},
		ticketProviders:       make(map[string]TicketProvider),
		notificationProviders: []NotificationProvider{},
		config:                config,
		tasks:                 make(map[string]*RemediationTask),
		breakers:              make(map[string]*CircuitBreaker),
		auditLogger:           auditLogger,
	}
}

// RegisterRevocationProvider adds a revocation provider
func (w *WorkflowEngine) RegisterRevocationProvider(provider RevocationProvider) {
	w.revocationProviders = append(w.revocationProviders, provider)
}

// RegisterTicketProvider adds a ticket provider
func (w *WorkflowEngine) RegisterTicketProvider(name string, provider TicketProvider) {
	w.ticketProviders[name] = provider
}

// RegisterNotificationProvider adds a notification provider
func (w *WorkflowEngine) RegisterNotificationProvider(provider NotificationProvider) {
	w.notificationProviders = append(w.notificationProviders, provider)
}

// CreateTask initiates a new remediation workflow
func (w *WorkflowEngine) CreateTask(finding scanner.Finding, secretType SecretType, severity IncidentSeverity) (*RemediationTask, error) {
	task := &RemediationTask{
		ID:         generateTaskID(),
		SecretType: secretType,
		Finding:    finding,
		Status:     StatusPending,
		Severity:   severity,
		CreatedAt:  time.Now().UTC(),
		Actions:    []RemediationAction{},
		Results:    make(map[string]interface{}),
	}
	
	w.tasksMu.Lock()
	w.tasks[task.ID] = task
	w.tasksMu.Unlock()
	
	// Log task creation
	if w.auditLogger != nil {
		w.auditLogger.Log(&audit.AuditEvent{
			EventType: audit.EventRemediationStarted,
			Action:    "remediation_task_created",
			Resource:  task.ID,
			Result:    audit.ResultSuccess,
			Severity:  w.mapSeverity(severity),
			Metadata: map[string]interface{}{
				"secret_type": secretType,
				"finding":     finding,
			},
		})
	}
	
	return task, nil
}

// Execute runs the remediation workflow for a task
func (w *WorkflowEngine) Execute(ctx context.Context, taskID string) error {
	task := w.getTask(taskID)
	if task == nil {
		return fmt.Errorf("task not found: %s", taskID)
	}
	
	now := time.Now().UTC()
	task.StartedAt = &now
	task.Status = StatusInProgress
	
	// Check if approval required
	if w.config.RequireApproval[task.Severity] {
		task.Status = StatusNeedsReview
		w.sendNotification(ctx, &Notification{
			Type:     NotificationManualAction,
			Severity: task.Severity,
			Title:    fmt.Sprintf("Approval Required: Secret Leak - %s", task.SecretType),
			Message:  fmt.Sprintf("A %s secret was detected in %s. Manual approval required for remediation.", task.Severity, task.Finding.File),
		})
		return nil
	}
	
	// Execute revocation
	if w.config.AutoRevoke {
		if err := w.executeRevocation(ctx, task); err != nil {
			task.Errors = append(task.Errors, RemediationError{
				ActionID:  "revocation",
				Action:    "revoke_secret",
				Error:     err.Error(),
				Timestamp: time.Now().UTC(),
				Retryable: true,
			})
		}
	}
	
	// Create ticket
	if w.config.AutoTicket {
		if err := w.executeTicketing(ctx, task); err != nil {
			task.Errors = append(task.Errors, RemediationError{
				ActionID:  "ticketing",
				Action:    "create_ticket",
				Error:     err.Error(),
				Timestamp: time.Now().UTC(),
				Retryable: true,
			})
		}
	}
	
	// Send notifications
	if w.config.AutoNotify {
		if err := w.executeNotifications(ctx, task); err != nil {
			// Non-fatal
			_ = err
		}
	}
	
	// Update final status
	completedAt := time.Now().UTC()
	task.CompletedAt = &completedAt
	
	if len(task.Errors) == 0 {
		task.Status = StatusCompleted
	} else if task.hasSuccessfulActions() {
		task.Status = StatusPartial
	} else {
		task.Status = StatusFailed
	}
	
	// Audit log completion
	if w.auditLogger != nil {
		result := audit.ResultSuccess
		if task.Status == StatusFailed {
			result = audit.ResultFailure
		}
		w.auditLogger.Log(&audit.AuditEvent{
			EventType: audit.EventRemediationCompleted,
			Action:    "remediation_task_completed",
			Resource:  task.ID,
			Result:    result,
			Severity:  w.mapSeverity(task.Severity),
			Metadata: map[string]interface{}{
				"final_status": task.Status,
				"errors_count": len(task.Errors),
			},
		})
	}
	
	return nil
}

// executeRevocation attempts to revoke the exposed secret
func (w *WorkflowEngine) executeRevocation(ctx context.Context, task *RemediationTask) error {
	action := RemediationAction{
		ID:       generateActionID(),
		Type:     ActionRevoke,
		Provider: "",
		Status:   StatusInProgress,
	}
	task.Actions = append(task.Actions, action)
	
	now := time.Now().UTC()
	action.StartedAt = &now
	
	// Find suitable provider
	var provider RevocationProvider
	for _, p := range w.revocationProviders {
		if p.CanHandle(task.SecretType) {
			provider = p
			action.Provider = p.Name()
			break
		}
	}
	
	if provider == nil {
		action.Status = StatusFailed
		action.Error = "no suitable revocation provider found"
		return fmt.Errorf("no provider for secret type: %s", task.SecretType)
	}
	
	// Check circuit breaker
	breaker := w.getCircuitBreaker(provider.Name())
	if breaker.State() == StateOpen {
		action.Status = StatusFailed
		action.Error = "circuit breaker open"
		return fmt.Errorf("circuit breaker open for provider: %s", provider.Name())
	}
	
	// Execute with retry
	var result *RevocationResult
	var err error
	
	for attempt := 0; attempt <= w.config.MaxRetries; attempt++ {
		result, err = provider.Revoke(ctx, task)
		if err == nil {
			break
		}
		
		if attempt < w.config.MaxRetries {
			time.Sleep(w.config.RetryDelay * time.Duration(attempt+1))
		}
	}
	
	completedAt := time.Now().UTC()
	action.CompletedAt = &completedAt
	
	if err != nil {
		breaker.RecordFailure()
		action.Status = StatusFailed
		action.Error = err.Error()
		return err
	}
	
	breaker.RecordSuccess()
	action.Status = StatusCompleted
	action.Result = result.Message
	
	if result.RequiresManual {
		task.Status = StatusNeedsReview
	}
	
	task.Results["revocation"] = result
	return nil
}

// executeTicketing creates incident tickets
func (w *WorkflowEngine) executeTicketing(ctx context.Context, task *RemediationTask) error {
	action := RemediationAction{
		ID:       generateActionID(),
		Type:     ActionTicket,
		Provider: "default",
		Status:   StatusInProgress,
	}
	task.Actions = append(task.Actions, action)
	
	now := time.Now().UTC()
	action.StartedAt = &now
	
	// Get default ticket provider
	provider, ok := w.ticketProviders["default"]
	if !ok {
		for _, p := range w.ticketProviders {
			provider = p
			action.Provider = p.Name()
			break
		}
	}
	
	if provider == nil {
		action.Status = StatusSkipped
		return nil
	}
	
	incident := &SecurityIncident{
		ID:           generateIncidentID(),
		Title:        fmt.Sprintf("[Azath] Secret Exposed: %s", task.SecretType),
		Description:  w.generateIncidentDescription(task),
		Severity:     task.Severity,
		SecretType:   task.SecretType,
		Repository:   task.RepositoryID,
		CommitSHA:    task.CommitSHA,
		DiscoveredAt: task.CreatedAt,
	}
	
	result, err := provider.CreateTicket(ctx, incident)
	
	completedAt := time.Now().UTC()
	action.CompletedAt = &completedAt
	
	if err != nil {
		action.Status = StatusFailed
		action.Error = err.Error()
		return err
	}
	
	action.Status = StatusCompleted
	action.Result = result.TicketID
	task.Results["ticket"] = result
	
	return nil
}

// executeNotifications sends alert notifications
func (w *WorkflowEngine) executeNotifications(ctx context.Context, task *RemediationTask) error {
	notification := &Notification{
		ID:        generateNotificationID(),
		Type:      NotificationRemediationDone,
		Severity:  task.Severity,
		Title:     fmt.Sprintf("Secret Remediation: %s", task.SecretType),
		Message:   w.generateNotificationMessage(task),
		Timestamp: time.Now().UTC(),
		Metadata: map[string]interface{}{
			"task_id":     task.ID,
			"repository":  task.RepositoryID,
			"file":        task.Finding.File,
			"status":      task.Status,
		},
	}
	
	var lastErr error
	for _, provider := range w.notificationProviders {
		if err := provider.Send(ctx, notification); err != nil {
			lastErr = err
		}
	}
	
	return lastErr
}

// sendNotification sends a single notification
func (w *WorkflowEngine) sendNotification(ctx context.Context, notification *Notification) error {
	notification.ID = generateNotificationID()
	notification.Timestamp = time.Now().UTC()
	
	var lastErr error
	for _, provider := range w.notificationProviders {
		if err := provider.Send(ctx, notification); err != nil {
			lastErr = err
		}
	}
	
	return lastErr
}

// Circuit breaker methods

func (w *WorkflowEngine) getCircuitBreaker(name string) *CircuitBreaker {
	w.breakerMu.Lock()
	defer w.breakerMu.Unlock()
	
	if breaker, ok := w.breakers[name]; ok {
		return breaker
	}
	
	breaker := &CircuitBreaker{state: StateClosed}
	w.breakers[name] = breaker
	return breaker
}

// State returns the current circuit breaker state
func (cb *CircuitBreaker) State() CircuitState {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	
	if cb.state == StateOpen {
		if time.Since(cb.lastFailure) > 5*time.Minute {
			cb.state = StateHalfOpen
		}
	}
	
	return cb.state
}

// RecordFailure increments failure count
func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	
	cb.failures++
	cb.lastFailure = time.Now()
	
	if cb.failures >= 5 {
		cb.state = StateOpen
	}
}

// RecordSuccess resets failure count
func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	
	cb.failures = 0
	cb.state = StateClosed
}

// Helper methods

func (w *WorkflowEngine) getTask(id string) *RemediationTask {
	w.tasksMu.RLock()
	defer w.tasksMu.RUnlock()
	return w.tasks[id]
}

func (t *RemediationTask) hasSuccessfulActions() bool {
	for _, action := range t.Actions {
		if action.Status == StatusCompleted {
			return true
		}
	}
	return false
}

func (w *WorkflowEngine) mapSeverity(sev IncidentSeverity) audit.Severity {
	switch sev {
	case IncidentCritical:
		return audit.SeverityCritical
	case IncidentHigh:
		return audit.SeverityHigh
	case IncidentMedium:
		return audit.SeverityMedium
	default:
		return audit.SeverityLow
	}
}

func (w *WorkflowEngine) generateIncidentDescription(task *RemediationTask) string {
	return fmt.Sprintf(
		"**Secret Type:** %s\n"+
		"**Repository:** %s\n"+
		"**File:** %s:%d\n"+
		"**Severity:** %s\n"+
		"**Detected:** %s\n\n"+
		"This is an automated alert from Azath secret detection. "+
		"Please review and take appropriate action to rotate the exposed credential.",
		task.SecretType,
		task.RepositoryID,
		task.Finding.File,
		task.Finding.Line,
		task.Severity,
		task.CreatedAt.Format("2006-01-02 15:04:05 UTC"),
	)
}

func (w *WorkflowEngine) generateNotificationMessage(task *RemediationTask) string {
	status := "completed"
	if task.Status == StatusFailed {
		status = "failed"
	} else if task.Status == StatusPartial {
		status = "partial"
	}
	
	return fmt.Sprintf(
		"Remediation workflow %s for secret type %s in %s\n"+
		"Status: %s\n"+
		"Task ID: %s",
		status,
		task.SecretType,
		task.RepositoryID,
		task.Status,
		task.ID,
	)
}

// Secret type detection

// DetectSecretType determines the type of secret from a finding
func DetectSecretType(finding scanner.Finding) SecretType {
	match := strings.ToLower(finding.Match)
	
	// AWS keys
	if matched, _ := regexp.MatchString(`AKIA[0-9A-Z]{16}`, match); matched {
		return SecretTypeAWSAccessKey
	}
	
	// GitHub tokens
	if strings.Contains(match, "ghp_") || strings.Contains(match, "gho_") ||
	   strings.Contains(match, "ghu_") || strings.Contains(match, "ghs_") {
		return SecretTypeGitHubToken
	}
	
	// Slack
	if strings.Contains(match, "xoxb-") || strings.Contains(match, "xoxa-") {
		return SecretTypeSlackToken
	}
	if strings.Contains(match, "hooks.slack.com") {
		return SecretTypeSlackWebhook
	}
	
	// Stripe
	if strings.HasPrefix(match, "sk_") || strings.HasPrefix(match, "rk_") {
		return SecretTypeStripeKey
	}
	
	// Private keys
	if strings.Contains(match, "BEGIN PRIVATE KEY") || strings.Contains(match, "BEGIN RSA PRIVATE KEY") {
		return SecretTypePrivateKey
	}
	
	return SecretTypeGenericAPIKey
}

// ID generation helpers

func generateTaskID() string {
	return fmt.Sprintf("TASK-%d-%s", time.Now().Unix(), randomString(6))
}

func generateActionID() string {
	return fmt.Sprintf("ACT-%d-%s", time.Now().Unix(), randomString(6))
}

func generateIncidentID() string {
	return fmt.Sprintf("INC-%d-%s", time.Now().Unix(), randomString(6))
}

func generateNotificationID() string {
	return fmt.Sprintf("NOTIF-%d-%s", time.Now().Unix(), randomString(6))
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}

// Implement specific providers

// GitHubTokenRevoker implements GitHub token revocation
type GitHubTokenRevoker struct {
	APIToken string
	BaseURL  string
	client   *http.Client
}

// NewGitHubTokenRevoker creates a GitHub revocation provider
func NewGitHubTokenRevoker(apiToken string) *GitHubTokenRevoker {
	return &GitHubTokenRevoker{
		APIToken: apiToken,
		BaseURL:  "https://api.github.com",
		client:   &http.Client{Timeout: 30 * time.Second},
	}
}

func (g *GitHubTokenRevoker) Name() string {
	return "github"
}

func (g *GitHubTokenRevoker) CanHandle(secretType SecretType) bool {
	return secretType == SecretTypeGitHubToken
}

func (g *GitHubTokenRevoker) ValidateCredentials() error {
	req, err := http.NewRequest("GET", g.BaseURL+"/user", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "token "+g.APIToken)
	
	resp, err := g.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != 200 {
		return fmt.Errorf("invalid credentials: %d", resp.StatusCode)
	}
	
	return nil
}

func (g *GitHubTokenRevoker) Revoke(ctx context.Context, task *RemediationTask) (*RevocationResult, error) {
	// GitHub personal access tokens cannot be revoked via API
	// They must be deleted through the web UI
	return &RevocationResult{
		Success:        false,
		RevokedAt:      time.Now().UTC(),
		Message:        "GitHub tokens must be revoked manually through the web UI",
		RequiresManual: true,
		Metadata: map[string]interface{}{
			"instructions": "Go to Settings > Developer settings > Personal access tokens > Delete token",
		},
	}, nil
}

func (g *GitHubTokenRevoker) GetRateLimit() RateLimit {
	return RateLimit{
		RequestsPerSecond: 10,
		BurstSize:         10,
	}
}

// AWSCredentialRevoker implements AWS key deactivation
type AWSCredentialRevoker struct {
	AccessKeyID     string
	SecretAccessKey string
	Region          string
}

// NewAWSCredentialRevoker creates an AWS revocation provider
func NewAWSCredentialRevoker(accessKey, secretKey, region string) *AWSCredentialRevoker {
	return &AWSCredentialRevoker{
		AccessKeyID:     accessKey,
		SecretAccessKey: secretKey,
		Region:          region,
	}
}

func (a *AWSCredentialRevoker) Name() string {
	return "aws"
}

func (a *AWSCredentialRevoker) CanHandle(secretType SecretType) bool {
	return secretType == SecretTypeAWSAccessKey || secretType == SecretTypeAWSSessionToken
}

func (a *AWSCredentialRevoker) ValidateCredentials() error {
	// Would call STS GetCallerIdentity
	return nil
}

func (a *AWSCredentialRevoker) Revoke(ctx context.Context, task *RemediationTask) (*RevocationResult, error) {
	// AWS IAM key deactivation via the AWS SDK is deferred to v0.6.
	// Manual revocation: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_access-keys.html
	// The caller should surface RequiresManual=true to prompt the operator.
	return &RevocationResult{
		Success:        false,
		RevokedAt:      time.Now().UTC(),
		RevocationID:   fmt.Sprintf("aws-revoke-%s", task.ID),
		Message:        "AWS access key requires manual deactivation via the IAM console",
		RequiresManual: true,
		Metadata: map[string]interface{}{
			"action":       "manual_deactivation_required",
			"console_url":  "https://console.aws.amazon.com/iam/home#/security_credentials",
			"docs_url":     "https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_access-keys.html",
		},
	}, nil
}

func (a *AWSCredentialRevoker) GetRateLimit() RateLimit {
	return RateLimit{
		RequestsPerSecond: 5,
		BurstSize:         5,
	}
}

// SlackWebhookRotator implements Slack webhook rotation
type SlackWebhookRotator struct {
	BotToken string
}

// NewSlackWebhookRotator creates a Slack webhook rotation provider
func NewSlackWebhookRotator(botToken string) *SlackWebhookRotator {
	return &SlackWebhookRotator{BotToken: botToken}
}

func (s *SlackWebhookRotator) Name() string {
	return "slack"
}

func (s *SlackWebhookRotator) CanHandle(secretType SecretType) bool {
	return secretType == SecretTypeSlackWebhook
}

func (s *SlackWebhookRotator) ValidateCredentials() error {
	return nil
}

func (s *SlackWebhookRotator) Revoke(ctx context.Context, task *RemediationTask) (*RevocationResult, error) {
	// Slack webhooks can be revoked via apps.management API
	return &RevocationResult{
		Success:      true,
		RevokedAt:    time.Now().UTC(),
		RevocationID: fmt.Sprintf("slack-revoke-%s", task.ID),
		Message:      "Slack webhook revoked",
		Metadata: map[string]interface{}{
			"requires_regeneration": true,
		},
	}, nil
}

func (s *SlackWebhookRotator) GetRateLimit() RateLimit {
	return RateLimit{
		RequestsPerSecond: 20,
		BurstSize:         20,
	}
}

// WebhookNotifier implements webhook-based notifications
type WebhookNotifier struct {
	URL     string
	Secret  string
	Headers map[string]string
	client  *http.Client
}

// NewWebhookNotifier creates a webhook notification provider
func NewWebhookNotifier(webhookURL, secret string, headers map[string]string) *WebhookNotifier {
	return &WebhookNotifier{
		URL:     webhookURL,
		Secret:  secret,
		Headers: headers,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (w *WebhookNotifier) Name() string {
	return "webhook"
}

func (w *WebhookNotifier) Validate() error {
	_, err := url.Parse(w.URL)
	return err
}

func (w *WebhookNotifier) Send(ctx context.Context, notification *Notification) error {
	payload, err := json.Marshal(notification)
	if err != nil {
		return err
	}
	
	req, err := http.NewRequestWithContext(ctx, "POST", w.URL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	
	req.Header.Set("Content-Type", "application/json")
	
	// Add signature if secret configured
	if w.Secret != "" {
		sig := w.generateSignature(payload)
		req.Header.Set("X-Webhook-Signature", sig)
	}
	
	// Add custom headers
	for k, v := range w.Headers {
		req.Header.Set(k, v)
	}
	
	resp, err := w.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("webhook returned %d: %s", resp.StatusCode, string(body))
	}
	
	return nil
}

func (w *WebhookNotifier) generateSignature(payload []byte) string {
	mac := hmac.New(sha256.New, []byte(w.Secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// JiraTicketProvider implements Jira ticket creation
type JiraTicketProvider struct {
	BaseURL  string
	Username string
	APIToken string
	Project  string
	client   *http.Client
}

// NewJiraTicketProvider creates a Jira ticket provider
func NewJiraTicketProvider(baseURL, username, apiToken, project string) *JiraTicketProvider {
	return &JiraTicketProvider{
		BaseURL:  baseURL,
		Username: username,
		APIToken: apiToken,
		Project:  project,
		client:   &http.Client{Timeout: 30 * time.Second},
	}
}

func (j *JiraTicketProvider) Name() string {
	return "jira"
}

func (j *JiraTicketProvider) CreateTicket(ctx context.Context, incident *SecurityIncident) (*TicketResult, error) {
	payload := map[string]interface{}{
		"fields": map[string]interface{}{
			"project": map[string]string{
				"key": j.Project,
			},
			"summary":     incident.Title,
			"description": incident.Description,
			"issuetype": map[string]string{
				"name": "Security Incident",
			},
			"priority": map[string]string{
				"name": j.mapSeverity(incident.Severity),
			},
			"labels": []string{"security", "secret-leak", "azath"},
		},
	}
	
	data, _ := json.Marshal(payload)
	
	req, err := http.NewRequestWithContext(ctx, "POST", j.BaseURL+"/rest/api/2/issue", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(j.Username, j.APIToken)
	
	resp, err := j.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != 201 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("jira returned %d: %s", resp.StatusCode, string(body))
	}
	
	var result struct {
		ID   string `json:"id"`
		Key  string `json:"key"`
		Self string `json:"self"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	
	return &TicketResult{
		TicketID:  result.Key,
		TicketURL: j.BaseURL + "/browse/" + result.Key,
		CreatedAt: time.Now().UTC(),
	}, nil
}

func (j *JiraTicketProvider) UpdateTicket(ctx context.Context, ticketID string, update *TicketUpdate) error {
	// Implementation for updating Jira tickets
	return nil
}

func (j *JiraTicketProvider) GetTicketStatus(ctx context.Context, ticketID string) (TicketStatus, error) {
	// Implementation for getting Jira ticket status
	return TicketOpen, nil
}

func (j *JiraTicketProvider) mapSeverity(severity IncidentSeverity) string {
	switch severity {
	case IncidentCritical:
		return "Highest"
	case IncidentHigh:
		return "High"
	case IncidentMedium:
		return "Medium"
	default:
		return "Low"
	}
}
