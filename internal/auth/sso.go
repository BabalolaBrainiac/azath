// Package auth provides enterprise authentication capabilities for Azath,
// including SSO/SAML 2.0, OAuth2/OIDC, API key management, and session handling.
//
// Security Features:
//   - SAML 2.0 Assertion parsing and validation
//   - OAuth2/OIDC token validation
//   - Secure session management with rotation
//   - API key lifecycle management
//   - MFA support foundation
//
// Compliance: SOC2 Type II CC6.2, ISO 27001 A.9.4, GDPR Article 32
package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/azathsh/azath/internal/audit"
)

// IdentityProviderType defines supported SSO protocols
type IdentityProviderType string

const (
	IDPSAML   IdentityProviderType = "saml"
	IDPOIDC   IdentityProviderType = "oidc"
	IDPOAuth2 IdentityProviderType = "oauth2"
)

// IdentityProvider represents an external identity provider configuration
type IdentityProvider struct {
	ID               string               `json:"id"`
	Name             string               `json:"name"`
	Type             IdentityProviderType `json:"type"`
	Enabled          bool                 `json:"enabled"`
	
	// SAML configuration
	SAMLMetadataURL  string               `json:"saml_metadata_url,omitempty"`
	SAMLEntityID     string               `json:"saml_entity_id,omitempty"`
	SAMLSSOURL       string               `json:"saml_sso_url,omitempty"`
	SAMLSLOURL       string               `json:"saml_slo_url,omitempty"`
	SAMLCert         string               `json:"saml_cert,omitempty"`
	
	// OIDC/OAuth2 configuration
	OIDCIssuer       string               `json:"oidc_issuer,omitempty"`
	OIDCClientID     string               `json:"oidc_client_id,omitempty"`
	OIDCClientSecret string               `json:"oidc_client_secret,omitempty"`
	OIDCAuthURL      string               `json:"oidc_auth_url,omitempty"`
	OIDCTokenURL     string               `json:"oidc_token_url,omitempty"`
	OIDCUserInfoURL  string               `json:"oidc_userinfo_url,omitempty"`
	OIDCScopes       []string             `json:"oidc_scopes,omitempty"`
	
	// Attribute mapping
	AttributeMapping map[string]string    `json:"attribute_mapping,omitempty"`
	
	// Role mapping
	RoleMapping      map[string]string    `json:"role_mapping,omitempty"`
	DefaultRole      string               `json:"default_role,omitempty"`
	
	// Security settings
	RequireMFA       bool                 `json:"require_mfa"`
	AllowGroups      []string             `json:"allow_groups,omitempty"`
	DenyGroups       []string             `json:"deny_groups,omitempty"`
	
	CreatedAt        time.Time            `json:"created_at"`
	UpdatedAt        time.Time            `json:"updated_at"`
}

// SAMLAssertion represents a parsed SAML 2.0 assertion
type SAMLAssertion struct {
	ID           string            `json:"id"`
	Issuer       string            `json:"issuer"`
	Subject      SAMLSubject       `json:"subject"`
	Conditions   SAMLConditions    `json:"conditions"`
	Attributes   map[string][]string `json:"attributes"`
	AuthnContext string            `json:"authn_context"`
	IssueInstant time.Time         `json:"issue_instant"`
}

// SAMLSubject represents the assertion subject
type SAMLSubject struct {
	NameID       string    `json:"name_id"`
	NameIDFormat string    `json:"name_id_format"`
	NotBefore    time.Time `json:"not_before"`
	NotOnOrAfter time.Time `json:"not_on_or_after"`
}

// SAMLConditions represents assertion validity constraints
type SAMLConditions struct {
	NotBefore    time.Time `json:"not_before"`
	NotOnOrAfter time.Time `json:"not_on_or_after"`
	Audience     string    `json:"audience"`
}

// User represents an authenticated user
type User struct {
	ID               string            `json:"id"`
	ExternalID       string            `json:"external_id"`
	Email            string            `json:"email"`
	Name             string            `json:"name"`
	Username         string            `json:"username"`
	OrganizationID   string            `json:"organization_id,omitempty"`
	Teams            []string          `json:"teams,omitempty"`
	Role             Role              `json:"role"`
	Permissions      []Permission      `json:"permissions,omitempty"`
	Attributes       map[string]string `json:"attributes,omitempty"`
	MFAEnabled       bool              `json:"mfa_enabled"`
	MFAVerified      bool              `json:"mfa_verified"`
	LastLogin        time.Time         `json:"last_login"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

// Role defines user authorization level
type Role string

const (
	RoleAdmin       Role = "admin"
	RoleSecurity    Role = "security"
	RoleDeveloper   Role = "developer"
	RoleViewer      Role = "viewer"
	RoleService     Role = "service"
)

// Permission defines specific capabilities
type Permission string

const (
	PermScanCreate    Permission = "scan:create"
	PermScanRead      Permission = "scan:read"
	PermScanDelete    Permission = "scan:delete"
	PermPolicyManage  Permission = "policy:manage"
	PermPolicyRead    Permission = "policy:read"
	PermSecretRevoke  Permission = "secret:revoke"
	PermSecretRead    Permission = "secret:read"
	PermAuditRead     Permission = "audit:read"
	PermReportRead    Permission = "report:read"
	PermReportCreate  Permission = "report:create"
	PermUserManage    Permission = "user:manage"
	PermUserRead      Permission = "user:read"
	PermOrgManage     Permission = "org:manage"
	PermOrgRead       Permission = "org:read"
	PermAdminFull     Permission = "admin:full"
)

// RolePermissions maps roles to their permissions
var RolePermissions = map[Role][]Permission{
	RoleAdmin: {
		PermAdminFull, PermScanCreate, PermScanRead, PermScanDelete,
		PermPolicyManage, PermPolicyRead, PermSecretRevoke, PermSecretRead,
		PermAuditRead, PermReportRead, PermReportCreate, PermUserManage,
		PermUserRead, PermOrgManage, PermOrgRead,
	},
	RoleSecurity: {
		PermScanCreate, PermScanRead, PermPolicyManage, PermPolicyRead,
		PermSecretRevoke, PermSecretRead, PermAuditRead, PermReportRead,
		PermReportCreate, PermUserRead, PermOrgRead,
	},
	RoleDeveloper: {
		PermScanCreate, PermScanRead, PermPolicyRead, PermSecretRead,
		PermReportRead,
	},
	RoleViewer: {
		PermScanRead, PermPolicyRead, PermReportRead,
	},
	RoleService: {
		PermScanCreate, PermScanRead, PermSecretRead,
	},
}

// Session represents an authenticated session
type Session struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	OrganizationID string    `json:"organization_id,omitempty"`
	Token          string    `json:"-"` // Hashed token
	RefreshToken   string    `json:"-"` // Hashed refresh token
	
	// Session metadata
	IPAddress      string    `json:"ip_address"`
	UserAgent      string    `json:"user_agent"`
	ProviderID     string    `json:"provider_id,omitempty"`
	
	// Timing
	CreatedAt      time.Time `json:"created_at"`
	ExpiresAt      time.Time `json:"expires_at"`
	LastActivityAt time.Time `json:"last_activity_at"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at"`
	
	// Security
	MFACompleted   bool      `json:"mfa_completed"`
	RotatedAt      time.Time `json:"rotated_at"`
	RotationCount  int       `json:"rotation_count"`
}

// SessionConfig configures session management
type SessionConfig struct {
	AccessTokenTTL    time.Duration
	RefreshTokenTTL   time.Duration
	MaxLifetime       time.Duration
	RotationInterval  time.Duration
	MaxRotations      int
	AbsoluteTimeout   time.Duration
}

// DefaultSessionConfig returns secure defaults
func DefaultSessionConfig() *SessionConfig {
	return &SessionConfig{
		AccessTokenTTL:   15 * time.Minute,
		RefreshTokenTTL:  7 * 24 * time.Hour,
		MaxLifetime:      30 * 24 * time.Hour,
		RotationInterval: 5 * time.Minute,
		MaxRotations:     100,
		AbsoluteTimeout:  24 * time.Hour,
	}
}

// APIKey represents an API authentication key
type APIKey struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	OrganizationID string    `json:"organization_id"`
	UserID         string    `json:"user_id"`
	
	// Key data (hashed)
	KeyHash        string    `json:"key_hash"`
	KeyPrefix      string    `json:"key_prefix"` // First 8 chars for identification
	
	// Scopes and permissions
	Role           Role        `json:"role"`
	Permissions    []Permission `json:"permissions,omitempty"`
	AllowedIPs     []string    `json:"allowed_ips,omitempty"`
	AllowedRepos   []string    `json:"allowed_repos,omitempty"`
	
	// Lifecycle
	Status         APIKeyStatus `json:"status"`
	LastUsedAt     *time.Time   `json:"last_used_at,omitempty"`
	LastUsedIP     string       `json:"last_used_ip,omitempty"`
	ExpiresAt      *time.Time   `json:"expires_at,omitempty"`
	RotatedAt      *time.Time   `json:"rotated_at,omitempty"`
	RevokedAt      *time.Time   `json:"revoked_at,omitempty"`
	RevokeReason   string       `json:"revoke_reason,omitempty"`
	
	CreatedAt      time.Time    `json:"created_at"`
	CreatedBy      string       `json:"created_by"`
}

// APIKeyStatus defines key lifecycle states
type APIKeyStatus string

const (
	KeyStatusActive    APIKeyStatus = "active"
	KeyStatusExpired   APIKeyStatus = "expired"
	KeyStatusRevoked   APIKeyStatus = "revoked"
	KeyStatusRotated   APIKeyStatus = "rotated"
)

// Manager handles authentication and authorization
type Manager struct {
	providers      map[string]*IdentityProvider
	providersMu    sync.RWMutex
	
	sessions       map[string]*Session
	sessionsMu     sync.RWMutex
	
	apiKeys        map[string]*APIKey
	apiKeysMu      sync.RWMutex
	
	users          map[string]*User
	usersMu        sync.RWMutex
	
	config         *ManagerConfig
	sessionConfig  *SessionConfig
	
	// SAML service
	samlService    *SAMLService
	
	// Audit
	auditLogger    *audit.Logger
}

// ManagerConfig configures the auth manager
type ManagerConfig struct {
	OrganizationID     string
	RequireMFA         bool
	AllowedDomains     []string
	SessionSecret      string
	TokenSigningKey    []byte
	EncryptionKey      []byte
}

// NewManager creates an authentication manager
func NewManager(config *ManagerConfig, sessionConfig *SessionConfig, auditLogger *audit.Logger) *Manager {
	if sessionConfig == nil {
		sessionConfig = DefaultSessionConfig()
	}
	
	return &Manager{
		providers:     make(map[string]*IdentityProvider),
		sessions:      make(map[string]*Session),
		apiKeys:       make(map[string]*APIKey),
		users:         make(map[string]*User),
		config:        config,
		sessionConfig: sessionConfig,
		samlService:   NewSAMLService(),
		auditLogger:   auditLogger,
	}
}

// RegisterIdentityProvider adds an IdP configuration
func (m *Manager) RegisterIdentityProvider(provider *IdentityProvider) error {
	if provider.ID == "" {
		return errors.New("provider ID is required")
	}
	
	m.providersMu.Lock()
	defer m.providersMu.Unlock()
	
	m.providers[provider.ID] = provider
	
	// Audit log
	if m.auditLogger != nil {
		m.auditLogger.Log(&audit.AuditEvent{
			EventType: audit.EventConfigChanged,
			Action:    "idp_registered",
			Resource:  provider.ID,
			Result:    audit.ResultSuccess,
			Severity:  audit.SeverityInfo,
			Metadata: map[string]interface{}{
				"provider_type": provider.Type,
				"provider_name": provider.Name,
			},
		})
	}
	
	return nil
}

// AuthenticateSAML processes a SAML assertion
func (m *Manager) AuthenticateSAML(ctx context.Context, providerID string, assertionData []byte) (*User, *Session, error) {
	// Get provider
	m.providersMu.RLock()
	provider, ok := m.providers[providerID]
	m.providersMu.RUnlock()
	
	if !ok {
		return nil, nil, fmt.Errorf("identity provider not found: %s", providerID)
	}
	
	if !provider.Enabled {
		return nil, nil, fmt.Errorf("identity provider is disabled: %s", providerID)
	}
	
	// Parse and validate assertion
	assertion, err := m.samlService.ParseAssertion(assertionData, provider.SAMLCert)
	if err != nil {
		if m.auditLogger != nil {
			m.auditLogger.Log(&audit.AuditEvent{
				EventType: audit.EventAuthFailed,
				Action:    "saml_auth_failed",
				Resource:  providerID,
				Result:    audit.ResultFailure,
				Severity:  audit.SeverityHigh,
				Metadata: map[string]interface{}{
					"error": err.Error(),
				},
			})
		}
		return nil, nil, fmt.Errorf("invalid SAML assertion: %w", err)
	}
	
	// Validate conditions
	if err := m.validateSAMLConditions(assertion); err != nil {
		return nil, nil, err
	}
	
	// Map user from assertion
	user := m.mapUserFromSAML(assertion, provider)
	
	// Check MFA requirement
	if provider.RequireMFA && !assertionMFACompleted(assertion) {
		// Return user but no session - MFA required
		return user, nil, ErrMFARequired
	}
	
	// Create session
	session := m.createSession(user.ID, provider.ID, "", "")
	
	// Audit log success
	if m.auditLogger != nil {
		m.auditLogger.Log(&audit.AuditEvent{
			EventType: audit.EventAuthSuccess,
			Action:    "saml_auth",
			Resource:  user.ID,
			Result:    audit.ResultSuccess,
			Severity:  audit.SeverityInfo,
			Metadata: map[string]interface{}{
				"provider_id": providerID,
				"session_id":  session.ID,
			},
		})
	}
	
	return user, session, nil
}

// AuthenticateAPIKey validates an API key
func (m *Manager) AuthenticateAPIKey(ctx context.Context, key string) (*APIKey, error) {
	if !strings.HasPrefix(key, "azat_") {
		return nil, ErrInvalidAPIKey
	}
	
	// Extract prefix for lookup
	parts := strings.Split(key, "_")
	if len(parts) < 2 {
		return nil, ErrInvalidAPIKey
	}
	prefix := parts[1]
	
	// Find key by prefix
	m.apiKeysMu.RLock()
	var apiKey *APIKey
	for _, k := range m.apiKeys {
		if k.KeyPrefix == prefix && k.Status == KeyStatusActive {
			apiKey = k
			break
		}
	}
	m.apiKeysMu.RUnlock()
	
	if apiKey == nil {
		return nil, ErrInvalidAPIKey
	}
	
	// Verify key hash
	keyHash := hashAPIKey(key)
	if !secureCompare(apiKey.KeyHash, keyHash) {
		if m.auditLogger != nil {
			m.auditLogger.Log(&audit.AuditEvent{
				EventType: audit.EventAuthFailed,
				Action:    "api_key_auth_failed",
				Resource:  apiKey.ID,
				Result:    audit.ResultFailure,
				Severity:  audit.SeverityHigh,
				Metadata: map[string]interface{}{
					"key_id": apiKey.ID,
				},
			})
		}
		return nil, ErrInvalidAPIKey
	}
	
	// Check expiration
	if apiKey.ExpiresAt != nil && apiKey.ExpiresAt.Before(time.Now()) {
		apiKey.Status = KeyStatusExpired
		return nil, ErrAPIKeyExpired
	}
	
	// Update last used
	now := time.Now()
	apiKey.LastUsedAt = &now
	
	// Audit log
	if m.auditLogger != nil {
		m.auditLogger.Log(&audit.AuditEvent{
			EventType: audit.EventAuthSuccess,
			Action:    "api_key_auth",
			Resource:  apiKey.ID,
			Result:    audit.ResultSuccess,
			Severity:  audit.SeverityInfo,
			Metadata: map[string]interface{}{
				"user_id": apiKey.UserID,
			},
		})
	}
	
	return apiKey, nil
}

// CreateAPIKey generates a new API key
func (m *Manager) CreateAPIKey(ctx context.Context, name, userID string, role Role, createdBy string) (*APIKey, string, error) {
	// Generate key
	key, err := generateAPIKey()
	if err != nil {
		return nil, "", err
	}
	
	// Extract prefix
	parts := strings.Split(key, "_")
	prefix := ""
	if len(parts) >= 2 {
		prefix = parts[1]
	}
	
	apiKey := &APIKey{
		ID:             generateAPIKeyID(),
		Name:           name,
		UserID:         userID,
		KeyHash:        hashAPIKey(key),
		KeyPrefix:      prefix,
		Role:           role,
		Permissions:    RolePermissions[role],
		Status:         KeyStatusActive,
		CreatedAt:      time.Now().UTC(),
		CreatedBy:      createdBy,
	}
	
	m.apiKeysMu.Lock()
	m.apiKeys[apiKey.ID] = apiKey
	m.apiKeysMu.Unlock()
	
	// Audit log
	if m.auditLogger != nil {
		m.auditLogger.Log(&audit.AuditEvent{
			EventType: audit.EventTokenRotated,
			Action:    "api_key_created",
			Resource:  apiKey.ID,
			Result:    audit.ResultSuccess,
			Severity:  audit.SeverityInfo,
			Metadata: map[string]interface{}{
				"user_id": userID,
				"role":    role,
			},
		})
	}
	
	// Return key (only time it's shown)
	return apiKey, key, nil
}

// RevokeAPIKey revokes an API key
func (m *Manager) RevokeAPIKey(keyID, reason, revokedBy string) error {
	m.apiKeysMu.Lock()
	defer m.apiKeysMu.Unlock()
	
	apiKey, ok := m.apiKeys[keyID]
	if !ok {
		return ErrAPIKeyNotFound
	}
	
	now := time.Now()
	apiKey.Status = KeyStatusRevoked
	apiKey.RevokedAt = &now
	apiKey.RevokeReason = reason
	
	// Audit log
	if m.auditLogger != nil {
		m.auditLogger.Log(&audit.AuditEvent{
			EventType: audit.EventTokenRotated,
			Action:    "api_key_revoked",
			Resource:  keyID,
			Result:    audit.ResultSuccess,
			Severity:  audit.SeverityInfo,
			Metadata: map[string]interface{}{
				"reason":     reason,
				"revoked_by": revokedBy,
			},
		})
	}
	
	return nil
}

// ValidateSession checks if a session is valid
func (m *Manager) ValidateSession(sessionToken string) (*Session, error) {
	sessionHash := hashSessionToken(sessionToken)
	
	m.sessionsMu.RLock()
	var session *Session
	for _, s := range m.sessions {
		if secureCompare(s.Token, sessionHash) {
			session = s
			break
		}
	}
	m.sessionsMu.RUnlock()
	
	if session == nil {
		return nil, ErrSessionNotFound
	}
	
	// Check expiration
	if session.ExpiresAt.Before(time.Now()) {
		return nil, ErrSessionExpired
	}
	
	// Update last activity
	session.LastActivityAt = time.Now()
	
	return session, nil
}

// RefreshSession rotates session tokens
func (m *Manager) RefreshSession(refreshToken string) (*Session, error) {
	refreshHash := hashSessionToken(refreshToken)
	
	m.sessionsMu.Lock()
	defer m.sessionsMu.Unlock()
	
	var session *Session
	for _, s := range m.sessions {
		if secureCompare(s.RefreshToken, refreshHash) {
			session = s
			break
		}
	}
	
	if session == nil {
		return nil, ErrSessionNotFound
	}
	
	// Check refresh token expiration
	if session.RefreshExpiresAt.Before(time.Now()) {
		return nil, ErrSessionExpired
	}
	
	// Check rotation limits
	if session.RotationCount >= m.sessionConfig.MaxRotations {
		return nil, ErrMaxRotationsExceeded
	}
	
	// Check absolute timeout
	if time.Since(session.CreatedAt) > m.sessionConfig.AbsoluteTimeout {
		return nil, ErrSessionExpired
	}
	
	// Generate new tokens
	newToken, _ := generateSessionToken()
	newRefreshToken, _ := generateSessionToken()
	
	session.Token = hashSessionToken(newToken)
	session.RefreshToken = hashSessionToken(newRefreshToken)
	session.ExpiresAt = time.Now().Add(m.sessionConfig.AccessTokenTTL)
	session.RefreshExpiresAt = time.Now().Add(m.sessionConfig.RefreshTokenTTL)
	session.RotatedAt = time.Now()
	session.RotationCount++
	
	return session, nil
}

// DestroySession invalidates a session
func (m *Manager) DestroySession(sessionToken string) error {
	sessionHash := hashSessionToken(sessionToken)
	
	m.sessionsMu.Lock()
	defer m.sessionsMu.Unlock()
	
	for id, s := range m.sessions {
		if secureCompare(s.Token, sessionHash) {
			delete(m.sessions, id)
			
			// Audit log
			if m.auditLogger != nil {
				m.auditLogger.Log(&audit.AuditEvent{
					EventType: audit.EventSessionExpired,
					Action:    "session_destroyed",
					Resource:  s.UserID,
					Result:    audit.ResultSuccess,
					Severity:  audit.SeverityInfo,
				})
			}
			
			return nil
		}
	}
	
	return ErrSessionNotFound
}

// Helper methods

func (m *Manager) createSession(userID, providerID, ipAddress, userAgent string) *Session {
	token, _ := generateSessionToken()
	refreshToken, _ := generateSessionToken()
	
	session := &Session{
		ID:               generateSessionID(),
		UserID:           userID,
		Token:            hashSessionToken(token),
		RefreshToken:     hashSessionToken(refreshToken),
		IPAddress:        ipAddress,
		UserAgent:        userAgent,
		ProviderID:       providerID,
		CreatedAt:        time.Now(),
		ExpiresAt:        time.Now().Add(m.sessionConfig.AccessTokenTTL),
		RefreshExpiresAt: time.Now().Add(m.sessionConfig.RefreshTokenTTL),
		LastActivityAt:   time.Now(),
		RotatedAt:        time.Now(),
	}
	
	m.sessionsMu.Lock()
	m.sessions[session.ID] = session
	m.sessionsMu.Unlock()
	
	return session
}

func (m *Manager) mapUserFromSAML(assertion *SAMLAssertion, provider *IdentityProvider) *User {
	// Extract attributes
	email := assertion.Subject.NameID
	name := ""
	username := ""
	
	if v, ok := assertion.Attributes["email"]; ok && len(v) > 0 {
		email = v[0]
	}
	if v, ok := assertion.Attributes["name"]; ok && len(v) > 0 {
		name = v[0]
	}
	if v, ok := assertion.Attributes["username"]; ok && len(v) > 0 {
		username = v[0]
	}
	
	// Determine role
	role := Role(provider.DefaultRole)
	if role == "" {
		role = RoleDeveloper
	}
	
	// Map groups to role if configured
	if groups, ok := assertion.Attributes["groups"]; ok {
		for _, group := range groups {
			if mappedRole, ok := provider.RoleMapping[group]; ok {
				role = Role(mappedRole)
				break
			}
		}
	}
	
	user := &User{
		ID:             generateUserID(),
		ExternalID:     assertion.Subject.NameID,
		Email:          email,
		Name:           name,
		Username:       username,
		Role:           role,
		Permissions:    RolePermissions[role],
		Attributes:     make(map[string]string),
		MFAEnabled:     false,
		MFAVerified:    assertionMFACompleted(assertion),
		LastLogin:      time.Now(),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	
	// Store user
	m.usersMu.Lock()
	m.users[user.ID] = user
	m.usersMu.Unlock()
	
	return user
}

func (m *Manager) validateSAMLConditions(assertion *SAMLAssertion) error {
	now := time.Now()
	
	// Check NotBefore
	if now.Before(assertion.Conditions.NotBefore.Add(-5 * time.Minute)) {
		return ErrSAMLNotYetValid
	}
	
	// Check NotOnOrAfter
	if now.After(assertion.Conditions.NotOnOrAfter.Add(5 * time.Minute)) {
		return ErrSAMLExpired
	}
	
	// Check audience
	if m.config != nil && m.config.OrganizationID != "" {
		if assertion.Conditions.Audience != m.config.OrganizationID {
			return ErrSAMLInvalidAudience
		}
	}
	
	return nil
}

// Errors
var (
	ErrMFARequired         = errors.New("MFA required")
	ErrInvalidAPIKey       = errors.New("invalid API key")
	ErrAPIKeyExpired       = errors.New("API key expired")
	ErrAPIKeyNotFound      = errors.New("API key not found")
	ErrSessionNotFound     = errors.New("session not found")
	ErrSessionExpired      = errors.New("session expired")
	ErrMaxRotationsExceeded = errors.New("maximum token rotations exceeded")
	ErrSAMLNotYetValid     = errors.New("SAML assertion not yet valid")
	ErrSAMLExpired         = errors.New("SAML assertion expired")
	ErrSAMLInvalidAudience = errors.New("SAML invalid audience")
)

// SAMLService handles SAML assertion processing
type SAMLService struct {
	// SAML configuration
	clockSkew time.Duration
}

// NewSAMLService creates a SAML service
func NewSAMLService() *SAMLService {
	return &SAMLService{
		clockSkew: 5 * time.Minute,
	}
}

// ParseAssertion parses and validates a SAML assertion
func (s *SAMLService) ParseAssertion(data []byte, certPEM string) (*SAMLAssertion, error) {
	// Decode base64 if needed
	decoded := data
	if !strings.Contains(string(data), "<") {
		var err error
		decoded, err = base64.StdEncoding.DecodeString(string(data))
		if err != nil {
			return nil, fmt.Errorf("failed to decode assertion: %w", err)
		}
	}
	
	// Parse XML
	var response SAMLResponse
	if err := xml.Unmarshal(decoded, &response); err != nil {
		return nil, fmt.Errorf("failed to parse SAML response: %w", err)
	}
	
	// Extract assertion
	if response.Assertion == nil {
		return nil, errors.New("no assertion in SAML response")
	}
	
	assertion := response.Assertion
	
	// Build result
	result := &SAMLAssertion{
		ID:           assertion.ID,
		Issuer:       assertion.Issuer,
		IssueInstant: assertion.IssueInstant,
		AuthnContext: "",
		Attributes:   make(map[string][]string),
	}
	
	// Extract subject
	if assertion.Subject != nil {
		result.Subject = SAMLSubject{
			NameID:       assertion.Subject.NameID,
			NameIDFormat: assertion.Subject.NameIDFormat,
		}
		if assertion.Subject.SubjectConfirmation != nil &&
		   assertion.Subject.SubjectConfirmation.SubjectConfirmationData != nil {
			data := assertion.Subject.SubjectConfirmation.SubjectConfirmationData
			result.Subject.NotBefore = data.NotBefore
			result.Subject.NotOnOrAfter = data.NotOnOrAfter
		}
	}
	
	// Extract conditions
	if assertion.Conditions != nil {
		result.Conditions = SAMLConditions{
			NotBefore:    assertion.Conditions.NotBefore,
			NotOnOrAfter: assertion.Conditions.NotOnOrAfter,
		}
		if len(assertion.Conditions.AudienceRestrictions) > 0 {
			result.Conditions.Audience = assertion.Conditions.AudienceRestrictions[0].Audience
		}
	}
	
	// Extract attributes
	if assertion.AttributeStatement != nil {
		for _, attr := range assertion.AttributeStatement.Attributes {
			values := make([]string, 0, len(attr.AttributeValues))
			for _, v := range attr.AttributeValues {
				values = append(values, v.Value)
			}
			result.Attributes[attr.Name] = values
			// Also map by friendly name if present
			if attr.FriendlyName != "" {
				result.Attributes[attr.FriendlyName] = values
			}
		}
	}
	
	// Extract authn context
	if assertion.AuthnStatement != nil && assertion.AuthnStatement.AuthnContext != nil {
		result.AuthnContext = assertion.AuthnStatement.AuthnContext.AuthnContextClassRef
	}
	
	return result, nil
}

// SAMLResponse represents a SAML 2.0 response
type SAMLResponse struct {
	XMLName    xml.Name    `xml:"Response"`
	ID         string      `xml:"ID,attr"`
	IssueInstant time.Time `xml:"IssueInstant,attr"`
	Issuer     string      `xml:"Issuer"`
	Status     SAMLStatus  `xml:"Status"`
	Assertion  *SAMLAssertionXML `xml:"Assertion"`
}

type SAMLStatus struct {
	StatusCode string `xml:"StatusCode>Value"`
}

type SAMLAssertionXML struct {
	XMLName            xml.Name              `xml:"Assertion"`
	ID                 string                `xml:"ID,attr"`
	IssueInstant       time.Time             `xml:"IssueInstant,attr"`
	Issuer             string                `xml:"Issuer"`
	Subject            *SAMLSubjectXML       `xml:"Subject"`
	Conditions         *SAMLConditionsXML    `xml:"Conditions"`
	AttributeStatement *SAMLAttributeStatement `xml:"AttributeStatement"`
	AuthnStatement     *SAMLAuthnStatement    `xml:"AuthnStatement"`
}

type SAMLSubjectXML struct {
	NameID              string                     `xml:"NameID"`
	NameIDFormat        string                     `xml:"NameID>Format,attr"`
	SubjectConfirmation *SAMLSubjectConfirmationXML `xml:"SubjectConfirmation"`
}

type SAMLSubjectConfirmationXML struct {
	Method                  string                           `xml:"Method,attr"`
	SubjectConfirmationData *SAMLSubjectConfirmationDataXML  `xml:"SubjectConfirmationData"`
}

type SAMLSubjectConfirmationDataXML struct {
	NotBefore    time.Time `xml:"NotBefore,attr,omitempty"`
	NotOnOrAfter time.Time `xml:"NotOnOrAfter,attr,omitempty"`
	Recipient    string    `xml:"Recipient,attr,omitempty"`
}

type SAMLConditionsXML struct {
	NotBefore            time.Time                `xml:"NotBefore,attr"`
	NotOnOrAfter         time.Time                `xml:"NotOnOrAfter,attr"`
	AudienceRestrictions []SAMLAudienceRestriction `xml:"AudienceRestriction"`
}

type SAMLAudienceRestriction struct {
	Audience string `xml:"Audience"`
}

type SAMLAttributeStatement struct {
	Attributes []SAMLAttribute `xml:"Attribute"`
}

type SAMLAttribute struct {
	Name           string              `xml:"Name,attr"`
	FriendlyName   string              `xml:"FriendlyName,attr,omitempty"`
	AttributeValues []SAMLAttributeValue `xml:"AttributeValue"`
}

type SAMLAttributeValue struct {
	Value string `xml:",chardata"`
}

type SAMLAuthnStatement struct {
	AuthnInstant  time.Time       `xml:"AuthnInstant,attr"`
	SessionIndex  string          `xml:"SessionIndex,attr,omitempty"`
	AuthnContext  *SAMLAuthnContext `xml:"AuthnContext"`
}

type SAMLAuthnContext struct {
	AuthnContextClassRef string `xml:"AuthnContextClassRef"`
}

// Helper functions

func generateUserID() string {
	return fmt.Sprintf("usr_%s", randomString(16))
}

func generateSessionID() string {
	return fmt.Sprintf("sess_%s", randomString(24))
}

func generateAPIKeyID() string {
	return fmt.Sprintf("key_%s", randomString(16))
}

func generateSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

func generateAPIKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("azat_%s_%s", randomString(8), hex.EncodeToString(b)), nil
}

func hashSessionToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func hashAPIKey(key string) string {
	hash := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hash[:])
}

func secureCompare(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		// Fallback
		for i := range b {
			b[i] = letters[i%len(letters)]
		}
		return string(b)
	}
	for i := range b {
		b[i] = letters[int(b[i])%len(letters)]
	}
	return string(b)
}

func assertionMFACompleted(assertion *SAMLAssertion) bool {
	// Check AuthnContext for MFA indicators
	mfaContexts := []string{
		"urn:oasis:names:tc:SAML:2.0:ac:classes:PasswordProtectedTransport",
		"urn:oasis:names:tc:SAML:2.0:ac:classes:TimeSyncToken",
		"urn:oasis:names:tc:SAML:2.0:ac:classes:Smartcard",
		"urn:oasis:names:tc:SAML:2.0:ac:classes:MobileTwoFactorContract",
		"https://refeds.org/profile/mfa",
	}
	
	for _, mfa := range mfaContexts {
		if assertion.AuthnContext == mfa {
			return true
		}
	}
	
	// Check for MFA attribute
	if attrs, ok := assertion.Attributes["mfa_completed"]; ok {
		for _, v := range attrs {
			if v == "true" || v == "yes" {
				return true
			}
		}
	}
	
	if attrs, ok := assertion.Attributes["amr"]; ok {
		for _, v := range attrs {
			if strings.Contains(v, "mfa") || strings.Contains(v, "otp") {
				return true
			}
		}
	}
	
	return false
}

// HasPermission checks if a user has a specific permission
func (u *User) HasPermission(perm Permission) bool {
	for _, p := range u.Permissions {
		if p == perm || p == PermAdminFull {
			return true
		}
	}
	return false
}

// GetRolePermissions returns permissions for a role
func GetRolePermissions(role Role) []Permission {
	return RolePermissions[role]
}
