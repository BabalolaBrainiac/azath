// Package licensing provides license management for Azath's tier system.
//
// The licensing system supports:
//   - Multiple license types (Personal, Team, Enterprise)
//   - Offline validation with Ed25519 cryptographic signatures
//   - Online validation with license server (PR #3)
//   - License expiration and renewal
//   - Seat-based licensing for teams
//   - Grace periods for expired licenses
//
// License Format:
//
//	AZATH-<TYPE>-<ID>-<SIGNATURE>
//	│     │      │    └─ Ed25519 signature over sha256(TYPE+"|"+ID+"|"+ISSUED_TO), base64 URL-encoded
//	│     │      └─ Unique identifier
//	│     └─ License type (PRO, ENT, TRIAL)
//	└─ Prefix
//
// Example:
//
//	AZATH-PRO-abc123def456-xxx...yyy
package licensing

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/azathsh/azath/internal/tier"
)

// embeddedPublicKey is the Ed25519 public key used to verify offline license signatures.
// The matching private key is stored in CCI context "azath-signing" as LICENSE_SIGNING_KEY
// and is never committed to the repository.
//
//go:embed pubkey.pem
var embeddedPublicKeyPEM []byte

// loadEmbeddedPublicKey parses the embedded PEM-encoded Ed25519 public key.
func loadEmbeddedPublicKey() (ed25519.PublicKey, error) {
	block, _ := pem.Decode(embeddedPublicKeyPEM)
	if block == nil {
		return nil, errors.New("licensing: failed to decode embedded public key PEM block")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("licensing: parse embedded public key: %w", err)
	}
	edPub, ok := pub.(ed25519.PublicKey)
	if !ok {
		return nil, fmt.Errorf("licensing: embedded key is %T, want ed25519.PublicKey", pub)
	}
	return edPub, nil
}

// VerifyLicenseKey verifies a license string's Ed25519 signature using the embedded public key.
// This function is exported so that internal/tier can inject it without creating a circular import.
// A non-nil error means the license is malformed, tampered, or signed by a different key.
func VerifyLicenseKey(licenseStr string) error {
	pub, err := loadEmbeddedPublicKey()
	if err != nil {
		return err
	}
	license, err := ParseLicense(licenseStr)
	if err != nil {
		return err
	}
	if license.Signature == "" {
		return errors.New("licensing: license has no signature")
	}
	return verifyEd25519Signature(pub, license)
}


// LicenseType represents the type of license
type LicenseType string

const (
	// TypeTrial is a time-limited evaluation license
	TypeTrial LicenseType = "TRIAL"
	// TypePersonal is an individual developer license
	TypePersonal LicenseType = "PERSONAL"
	// TypePro is a professional individual license
	TypePro LicenseType = "PRO"
	// TypeTeam is a small team license (up to 10 seats)
	TypeTeam LicenseType = "TEAM"
	// TypeEnterprise is an organization-wide license
	TypeEnterprise LicenseType = "ENTERPRISE"
	// TypeOEM is for embedded/OEM deployments
	TypeOEM LicenseType = "OEM"
)

// License represents a parsed and validated license
type License struct {
	// Raw contains the original license string
	Raw string `json:"-"`

	// Type is the license type
	Type LicenseType `json:"type"`

	// Tier maps to the product tier
	Tier tier.Tier `json:"tier"`

	// ID is the unique license identifier
	ID string `json:"id"`

	// IssuedTo identifies the license holder
	IssuedTo string `json:"issued_to"`

	// IssuedAt is when the license was created
	IssuedAt time.Time `json:"issued_at"`

	// ExpiresAt is when the license expires (zero for perpetual)
	ExpiresAt time.Time `json:"expires_at,omitempty"`

	// Seats is the number of allowed users (0 for unlimited)
	Seats int `json:"seats,omitempty"`

	// Features lists enabled feature flags
	Features []string `json:"features,omitempty"`

	// Metadata contains additional license data
	Metadata map[string]string `json:"metadata,omitempty"`

	// Signature is the cryptographic signature
	Signature string `json:"-"`

	// valid indicates if the license passed validation
	valid bool

	// validatedAt records when validation occurred
	validatedAt time.Time

	// validationError contains any validation error
	validationError error
}

// IsValid returns whether the license is currently valid
func (l *License) IsValid() bool {
	if l == nil {
		return false
	}
	if !l.valid {
		return false
	}
	if !l.ExpiresAt.IsZero() && time.Now().After(l.ExpiresAt) {
		return false
	}
	return true
}

// IsExpired returns true if the license has expired
func (l *License) IsExpired() bool {
	if l == nil || l.ExpiresAt.IsZero() {
		return false
	}
	return time.Now().After(l.ExpiresAt)
}

// DaysUntilExpiry returns days until license expires (-1 if perpetual)
func (l *License) DaysUntilExpiry() int {
	if l == nil || l.ExpiresAt.IsZero() {
		return -1
	}
	days := int(time.Until(l.ExpiresAt).Hours() / 24)
	if days < 0 {
		return 0
	}
	return days
}

// ValidatedAt returns when the license was last validated
func (l *License) ValidatedAt() time.Time {
	if l == nil {
		return time.Time{}
	}
	return l.validatedAt
}

// ValidationError returns any validation error
func (l *License) ValidationError() error {
	if l == nil {
		return fmt.Errorf("license is nil")
	}
	return l.validationError
}

// MaskedID returns a masked version of the license ID for display
func (l *License) MaskedID() string {
	if l == nil || len(l.ID) < 8 {
		return "****"
	}
	return l.ID[:4] + "****" + l.ID[len(l.ID)-4:]
}

// String returns a string representation of the license
func (l *License) String() string {
	if l == nil {
		return "<no license>"
	}
	return fmt.Sprintf("%s-%s (%s)", l.Type, l.MaskedID(), l.Tier.String())
}

// Info returns serializable license information (safe to expose)
func (l *License) Info() LicenseInfo {
	if l == nil {
		return LicenseInfo{Valid: false}
	}
	return LicenseInfo{
		Type:            l.Type,
		Tier:            l.Tier.String(),
		IssuedTo:        l.IssuedTo,
		IssuedAt:        l.IssuedAt,
		ExpiresAt:       l.ExpiresAt,
		Seats:           l.Seats,
		Features:        l.Features,
		Valid:           l.IsValid(),
		DaysUntilExpiry: l.DaysUntilExpiry(),
	}
}

// LicenseInfo is a safe, serializable representation of license info
type LicenseInfo struct {
	Type            LicenseType       `json:"type"`
	Tier            string            `json:"tier"`
	IssuedTo        string            `json:"issued_to,omitempty"`
	IssuedAt        time.Time         `json:"issued_at"`
	ExpiresAt       time.Time         `json:"expires_at,omitempty"`
	Seats           int               `json:"seats,omitempty"`
	Features        []string          `json:"features,omitempty"`
	Valid           bool              `json:"valid"`
	DaysUntilExpiry int               `json:"days_until_expiry,omitempty"`
	Metadata        map[string]string `json:"metadata,omitempty"`
}

// ValidationMode specifies how to validate licenses
type ValidationMode int

const (
	// ValidationModeOffline only validates locally (signature verification)
	ValidationModeOffline ValidationMode = iota
	// ValidationModeOnline contacts the license server for validation
	ValidationModeOnline
	// ValidationModeAuto tries online first, falls back to offline
	ValidationModeAuto
)

// Validator handles license validation operations
type Validator interface {
	// Validate checks if a license is valid
	Validate(license *License, mode ValidationMode) error

	// ValidateString parses and validates a license string
	ValidateString(licenseStr string, mode ValidationMode) (*License, error)
}

// Manager handles license operations and caching
type Manager struct {
	mu             sync.RWMutex
	current        *License
	validator      Validator
	mode           ValidationMode
	cachePath      string
	onStatusChange func(old, new LicenseStatus)

	// gracePeriod is how long to allow use after expiry
	gracePeriod time.Duration

	// lastValidation records when we last validated
	lastValidation time.Time

	// validationInterval is how often to re-validate
	validationInterval time.Duration

	// publicKey is the Ed25519 public key used for offline signature verification.
	// Defaults to the key embedded in pubkey.pem.
	publicKey ed25519.PublicKey

	// licenseAPIURL overrides the default https://api.azath.sh endpoint.
	// When empty, AZATH_LICENSE_API_URL or DefaultLicenseAPIURL is used.
	licenseAPIURL string
}

// LicenseStatus represents the current license state
type LicenseStatus int

const (
	// StatusNoLicense means no license is configured
	StatusNoLicense LicenseStatus = iota
	// StatusValid means the license is valid and active
	StatusValid
	// StatusExpired means the license has expired
	StatusExpired
	// StatusInvalid means the license failed validation
	StatusInvalid
	// StatusGracePeriod means the license expired but is within grace period
	StatusGracePeriod
)

func (s LicenseStatus) String() string {
	switch s {
	case StatusNoLicense:
		return "no-license"
	case StatusValid:
		return "valid"
	case StatusExpired:
		return "expired"
	case StatusInvalid:
		return "invalid"
	case StatusGracePeriod:
		return "grace-period"
	default:
		return "unknown"
	}
}

// ManagerOption configures the license manager
type ManagerOption func(*Manager)

// WithValidator sets a custom validator
func WithValidator(v Validator) ManagerOption {
	return func(m *Manager) {
		m.validator = v
	}
}

// WithValidationMode sets the validation mode
func WithValidationMode(mode ValidationMode) ManagerOption {
	return func(m *Manager) {
		m.mode = mode
	}
}

// WithCachePath sets where to cache the license
func WithCachePath(path string) ManagerOption {
	return func(m *Manager) {
		m.cachePath = path
	}
}

// WithPublicKey sets an explicit Ed25519 public key for signature verification,
// overriding the embedded pubkey.pem. Useful for testing with generated keys.
func WithPublicKey(key ed25519.PublicKey) ManagerOption {
	return func(m *Manager) {
		m.publicKey = key
	}
}

// WithLicenseAPIURL overrides the URL the online validator points at.
// When empty, AZATH_LICENSE_API_URL or DefaultLicenseAPIURL is used.
func WithLicenseAPIURL(url string) ManagerOption {
	return func(m *Manager) {
		m.licenseAPIURL = url
	}
}

// WithGracePeriod sets the grace period after expiry
func WithGracePeriod(d time.Duration) ManagerOption {
	return func(m *Manager) {
		m.gracePeriod = d
	}
}

// WithStatusCallback sets a callback for status changes
func WithStatusCallback(fn func(old, new LicenseStatus)) ManagerOption {
	return func(m *Manager) {
		m.onStatusChange = fn
	}
}

// NewManager creates a new license manager.
// By default it loads the embedded Ed25519 public key for offline signature verification.
func NewManager(opts ...ManagerOption) *Manager {
	m := &Manager{
		mode:               ValidationModeAuto,
		validationInterval: 24 * time.Hour,
		gracePeriod:        7 * 24 * time.Hour,
	}

	for _, opt := range opts {
		opt(m)
	}

	// Load embedded public key if none explicitly set.
	if m.publicKey == nil {
		if pub, err := loadEmbeddedPublicKey(); err == nil {
			m.publicKey = pub
		}
		// If loading fails we still function; verifySignature will be skipped.
	}

	if m.cachePath == "" {
		m.cachePath = defaultCachePath()
	}

	if m.validator == nil {
		m.validator = &defaultValidator{
			publicKey: m.publicKey,
			online:    newOnlineValidator(m.licenseAPIURL),
		}
	}

	return m
}

// Load loads the license from environment, cache, or config
func (m *Manager) Load() error {
	// Try environment variable first
	if licenseStr := os.Getenv("AZATH_LICENSE"); licenseStr != "" {
		return m.SetLicense(licenseStr)
	}

	// Try license file
	if licenseFile := os.Getenv("AZATH_LICENSE_FILE"); licenseFile != "" {
		data, err := os.ReadFile(licenseFile)
		if err == nil {
			return m.SetLicense(strings.TrimSpace(string(data)))
		}
	}

	// Try cache
	if m.cachePath != "" {
		data, err := os.ReadFile(m.cachePath)
		if err == nil {
			return m.SetLicense(strings.TrimSpace(string(data)))
		}
	}

	return nil
}

// SetLicense sets and validates a new license
func (m *Manager) SetLicense(licenseStr string) error {
	license, err := ParseLicense(licenseStr)
	if err != nil {
		return fmt.Errorf("invalid license format: %w", err)
	}

	// Validate
	if m.validator != nil {
		if err := m.validator.Validate(license, m.mode); err != nil {
			license.valid = false
			license.validationError = err
			return fmt.Errorf("license validation failed: %w", err)
		}
	}

	license.valid = true
	license.validatedAt = time.Now()

	// Update status
	m.mu.Lock()
	oldLicense := m.current
	m.current = license
	m.lastValidation = time.Now()
	m.mu.Unlock()

	// Notify status change
	if m.onStatusChange != nil {
		oldStatus := m.getStatus(oldLicense)
		newStatus := m.getStatus(license)
		if oldStatus != newStatus {
			m.onStatusChange(oldStatus, newStatus)
		}
	}

	// Cache the license
	if m.cachePath != "" {
		_ = m.cacheLicense(licenseStr)
	}

	return nil
}

// Current returns the current license
func (m *Manager) Current() *License {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.current
}

// Status returns the current license status
func (m *Manager) Status() LicenseStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.getStatus(m.current)
}

// getStatus determines the status of a license
func (m *Manager) getStatus(license *License) LicenseStatus {
	if license == nil {
		return StatusNoLicense
	}
	if !license.valid {
		return StatusInvalid
	}
	if license.IsExpired() {
		// Check if within grace period
		if time.Since(license.ExpiresAt) < m.gracePeriod {
			return StatusGracePeriod
		}
		return StatusExpired
	}
	return StatusValid
}

// IsValid returns whether the current license is valid
func (m *Manager) IsValid() bool {
	return m.Status() == StatusValid
}

// HasTier returns true if the current tier is at least the specified tier
func (m *Manager) HasTier(minTier tier.Tier) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.current == nil {
		return minTier == tier.CoreTier
	}

	// Check expiry and grace period
	if m.current.IsExpired() {
		if time.Since(m.current.ExpiresAt) >= m.gracePeriod {
			return minTier == tier.CoreTier
		}
	}

	return m.current.Tier >= minTier
}

// Refresh re-validates the current license
func (m *Manager) Refresh() error {
	m.mu.RLock()
	license := m.current
	m.mu.RUnlock()

	if license == nil {
		return nil
	}

	return m.SetLicense(license.Raw)
}

// cacheLicense saves the license to the cache file
func (m *Manager) cacheLicense(licenseStr string) error {
	dir := filepath.Dir(m.cachePath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	return os.WriteFile(m.cachePath, []byte(licenseStr), 0600)
}

// Clear removes the cached license
func (m *Manager) Clear() error {
	m.mu.Lock()
	m.current = nil
	m.mu.Unlock()

	if m.cachePath != "" {
		return os.Remove(m.cachePath)
	}
	return nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// License Parsing
// ═══════════════════════════════════════════════════════════════════════════════

// licenseRegex matches the standard license format
// AZATH-<TYPE>-<ID>-<SIGNATURE>
var licenseRegex = regexp.MustCompile(`^(?i)AZATH-([A-Z]+)-([A-Z0-9]+)-(.*)$`)

// ParseLicense parses a license string into a License struct
func ParseLicense(licenseStr string) (*License, error) {
	licenseStr = strings.TrimSpace(licenseStr)

	// Check format
	matches := licenseRegex.FindStringSubmatch(licenseStr)
	if len(matches) != 4 {
		// Try legacy format (azath_...)
		if strings.HasPrefix(licenseStr, "azath_") {
			return parseLegacyLicense(licenseStr)
		}
		return nil, fmt.Errorf("invalid license format")
	}

	licenseType := LicenseType(strings.ToUpper(matches[1]))
	id := matches[2]
	signature := matches[3]

	// Map license type to tier
	tier := typeToTier(licenseType)

	return &License{
		Raw:       licenseStr,
		Type:      licenseType,
		Tier:      tier,
		ID:        id,
		Signature: signature,
	}, nil
}

// parseLegacyLicense handles the old azath_ format
func parseLegacyLicense(licenseStr string) (*License, error) {
	// Legacy format: azath_<base64_data>
	parts := strings.SplitN(licenseStr[6:], "_", 2)
	if len(parts) < 1 {
		return nil, fmt.Errorf("invalid legacy license format")
	}

	return &License{
		Raw:  licenseStr,
		Type: TypePro,
		Tier: tier.ProTier,
		ID:   parts[0],
	}, nil
}

// typeToTier maps license types to product tiers
func typeToTier(t LicenseType) tier.Tier {
	switch t {
	case TypeTrial, TypePersonal, TypePro:
		return tier.ProTier
	case TypeTeam, TypeEnterprise, TypeOEM:
		return tier.EnterpriseTier
	default:
		return tier.CoreTier
	}
}

// ═══════════════════════════════════════════════════════════════════════════════
// Default Validator
// ═══════════════════════════════════════════════════════════════════════════════

type defaultValidator struct {
	publicKey ed25519.PublicKey
	online    *onlineValidator
}

func (v *defaultValidator) Validate(license *License, mode ValidationMode) error {
	if license == nil {
		return fmt.Errorf("license is nil")
	}

	// Always perform local validation first.
	if err := v.validateOffline(license); err != nil {
		return err
	}

	if mode == ValidationModeOffline || v.online == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := v.online.validateOnline(ctx, license)
	if err == nil {
		return nil
	}
	// In Auto mode, transport-level failures fall back to the offline result
	// we already established above. The user is intentionally allowed to keep
	// working offline; only a definitive server rejection blocks them.
	if mode == ValidationModeAuto && IsOnlineUnreachable(err) {
		return nil
	}
	return err
}

func (v *defaultValidator) validateOffline(license *License) error {
	// Basic validation
	if license.ID == "" {
		return fmt.Errorf("license ID is required")
	}

	// Check if already expired
	if !license.ExpiresAt.IsZero() && time.Now().After(license.ExpiresAt) {
		return fmt.Errorf("license expired on %s", license.ExpiresAt.Format(time.RFC3339))
	}

	// Verify signature if we have a public key
	if v.publicKey != nil && license.Signature != "" {
		if err := v.verifySignature(license); err != nil {
			return fmt.Errorf("signature verification failed: %w", err)
		}
	}

	return nil
}

func (v *defaultValidator) verifySignature(license *License) error {
	if v.publicKey == nil {
		return errors.New("licensing: no public key configured for signature verification")
	}
	return verifyEd25519Signature(v.publicKey, license)
}

// verifyEd25519Signature verifies an Ed25519 signature on a parsed license.
// Payload is sha256(Type + "|" + ID + "|" + IssuedTo).
func verifyEd25519Signature(pub ed25519.PublicKey, license *License) error {
	sig, err := base64.URLEncoding.DecodeString(license.Signature)
	if err != nil {
		// Fallback: try standard encoding (legacy licenses may use StdEncoding)
		sig, err = base64.StdEncoding.DecodeString(license.Signature)
		if err != nil {
			return fmt.Errorf("licensing: decode signature: %w", err)
		}
	}
	if len(sig) != ed25519.SignatureSize {
		return fmt.Errorf("licensing: signature length %d, want %d", len(sig), ed25519.SignatureSize)
	}

	payload := licenseSigningPayload(license)
	hash := sha256.Sum256([]byte(payload))

	if !ed25519.Verify(pub, hash[:], sig) {
		return errors.New("licensing: signature verification failed")
	}
	return nil
}

// licenseSigningPayload returns the canonical string used as signing input.
func licenseSigningPayload(license *License) string {
	return string(license.Type) + "|" + license.ID + "|" + license.IssuedTo
}

func (v *defaultValidator) ValidateString(licenseStr string, mode ValidationMode) (*License, error) {
	license, err := ParseLicense(licenseStr)
	if err != nil {
		return nil, err
	}

	if err := v.Validate(license, mode); err != nil {
		return nil, err
	}

	return license, nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// Key Generation (for license server use)
// ═══════════════════════════════════════════════════════════════════════════════

// GenerateKeyPair generates a new Ed25519 key pair for license signing.
// The private key should be stored securely (e.g., CCI context as LICENSE_SIGNING_KEY)
// and never committed to version control. The public key is embedded via pubkey.pem.
func GenerateKeyPair() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, nil, fmt.Errorf("licensing: generate Ed25519 key pair: %w", err)
	}
	return pub, priv, nil
}

// EncodePublicKey encodes an Ed25519 public key to PKIX PEM format for storage in pubkey.pem.
func EncodePublicKey(key ed25519.PublicKey) ([]byte, error) {
	pubBytes, err := x509.MarshalPKIXPublicKey(key)
	if err != nil {
		return nil, fmt.Errorf("licensing: marshal public key: %w", err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes}), nil
}

// DecodePublicKey decodes a PKIX PEM-encoded Ed25519 public key.
func DecodePublicKey(pemData []byte) (ed25519.PublicKey, error) {
	block, _ := pem.Decode(pemData)
	if block == nil {
		return nil, errors.New("licensing: failed to parse PEM block")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("licensing: parse public key: %w", err)
	}
	edPub, ok := pub.(ed25519.PublicKey)
	if !ok {
		return nil, fmt.Errorf("licensing: key is %T, want ed25519.PublicKey", pub)
	}
	return edPub, nil
}

// SignLicense creates a signed license string using an Ed25519 private key.
// This is for use by the license server only — the private key must never
// be embedded in or shipped with the Azath binary.
func SignLicense(licenseType LicenseType, id, issuedTo string, expiresAt time.Time, seats int, privateKey ed25519.PrivateKey) (string, error) {
	license := &License{
		Type:     licenseType,
		ID:       id,
		IssuedTo: issuedTo,
		ExpiresAt: expiresAt,
		Seats:    seats,
	}

	payload := licenseSigningPayload(license)
	hash := sha256.Sum256([]byte(payload))

	sig := ed25519.Sign(privateKey, hash[:])

	return fmt.Sprintf("AZATH-%s-%s-%s",
		licenseType,
		id,
		base64.URLEncoding.EncodeToString(sig),
	), nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// Utilities
// ═══════════════════════════════════════════════════════════════════════════════

// defaultCachePath returns the default path for license caching
func defaultCachePath() string {
	var configDir string

	switch runtime.GOOS {
	case "darwin":
		configDir = os.Getenv("HOME")
		if configDir != "" {
			configDir = filepath.Join(configDir, "Library", "Application Support", "azath")
		}
	case "windows":
		configDir = os.Getenv("LOCALAPPDATA")
		if configDir != "" {
			configDir = filepath.Join(configDir, "azath")
		}
	default: // Linux and others
		configDir = os.Getenv("XDG_CONFIG_HOME")
		if configDir == "" {
			home := os.Getenv("HOME")
			if home != "" {
				configDir = filepath.Join(home, ".config", "azath")
			}
		}
	}

	if configDir == "" {
		configDir = ".azath"
	}

	return filepath.Join(configDir, "license")
}

// GenerateMachineID generates a unique identifier for this machine
// Used for license binding (optional feature)
func GenerateMachineID() string {
	// Combine hostname and some system info
	hostname, _ := os.Hostname()
	data := fmt.Sprintf("%s-%s-%d", hostname, runtime.GOOS, runtime.NumCPU())
	hash := sha256.Sum256([]byte(data))
	return base64.URLEncoding.EncodeToString(hash[:16])
}

// ═══════════════════════════════════════════════════════════════════════════════
// Global Instance
// ═══════════════════════════════════════════════════════════════════════════════

var (
	globalManager     *Manager
	globalManagerOnce sync.Once
	globalMu          sync.RWMutex
)

// Global returns the global license manager
func Global() *Manager {
	globalManagerOnce.Do(func() {
		globalManager = NewManager()
		_ = globalManager.Load()
	})
	return globalManager
}

// SetGlobal sets a custom global manager
func SetGlobal(m *Manager) {
	globalMu.Lock()
	defer globalMu.Unlock()
	globalManager = m
	globalManagerOnce = sync.Once{}
}

// ResetGlobal resets the global manager (for testing)
func ResetGlobal() {
	globalMu.Lock()
	defer globalMu.Unlock()
	globalManager = nil
	globalManagerOnce = sync.Once{}
}
