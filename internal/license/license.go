// Package license handles license validation, storage, and offline support
// for the Azath product tier system.
package license

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/azathsh/azath/internal/tier"
)

// LicenseType represents the type of license
type LicenseType string

const (
	LicenseTypePersonal   LicenseType = "personal"
	LicenseTypeTeam       LicenseType = "team"
	LicenseTypeEnterprise LicenseType = "enterprise"
	LicenseTypeTrial      LicenseType = "trial"
	LicenseTypeOSS        LicenseType = "oss" // Open source contributors
)

// License represents a validated license
type License struct {
	ID           string      `json:"id"`
	Type         LicenseType `json:"type"`
	Tier         tier.Tier   `json:"tier"`
	Owner        string      `json:"owner"`
	Email        string      `json:"email"`
	Organization string      `json:"organization,omitempty"`
	IssuedAt     time.Time   `json:"issued_at"`
	ExpiresAt    *time.Time  `json:"expires_at,omitempty"`
	Features     []string    `json:"features,omitempty"` // Override features
	Seats        int         `json:"seats,omitempty"`    // For team/enterprise licenses
	Signature    string      `json:"signature"`
}

// IsValid checks if the license is currently valid
func (l *License) IsValid() bool {
	if l.ExpiresAt == nil {
		return true
	}
	return time.Now().Before(*l.ExpiresAt)
}

// IsExpired checks if the license has expired
func (l *License) IsExpired() bool {
	if l.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*l.ExpiresAt)
}

// DaysUntilExpiry returns the number of days until license expires
func (l *License) DaysUntilExpiry() int {
	if l.ExpiresAt == nil {
		return -1 // Never expires
	}
	diff := l.ExpiresAt.Sub(time.Now())
	return int(diff.Hours() / 24)
}

// GetTier returns the license tier
func (l *License) GetTier() tier.Tier {
	return l.Tier
}

// HasFeatureOverride checks if the license has a specific feature override
func (l *License) HasFeatureOverride(feature string) bool {
	for _, f := range l.Features {
		if f == feature {
			return true
		}
	}
	return false
}

// String returns a formatted license summary
func (l *License) String() string {
	var expiry string
	if l.ExpiresAt == nil {
		expiry = "Never"
	} else {
		days := l.DaysUntilExpiry()
		if days < 0 {
			expiry = "Expired"
		} else if days == 0 {
			expiry = "Today"
		} else {
			expiry = fmt.Sprintf("%d days", days)
		}
	}

	return fmt.Sprintf("%s License (%s) - Owner: %s - Expires: %s",
		strings.ToUpper(string(l.Type)),
		l.Tier.String(),
		l.Owner,
		expiry,
	)
}

// ToJSON serializes the license to JSON (without signature for verification)
func (l *License) ToJSON() ([]byte, error) {
	// Create a copy without signature for signing
	copy := *l
	copy.Signature = ""
	return json.Marshal(copy)
}

// Validator handles license validation
type Validator struct {
	publicKey string
}

// NewValidator creates a new license validator
func NewValidator(publicKey string) *Validator {
	return &Validator{
		publicKey: publicKey,
	}
}

// NewDefaultValidator creates a validator with the built-in public key
func NewDefaultValidator() *Validator {
	return &Validator{
		publicKey: "azath-default-key",
	}
}

// Validate validates a license string
func (v *Validator) Validate(licenseStr string) (*License, error) {
	if licenseStr == "" {
		return nil, fmt.Errorf("license string is empty")
	}

	// Try to decode as base64 first
	data, err := base64.StdEncoding.DecodeString(licenseStr)
	if err != nil {
		// Try as plain JSON
		data = []byte(licenseStr)
	}

	var license License
	if err := json.Unmarshal(data, &license); err != nil {
		return nil, fmt.Errorf("invalid license format: %w", err)
	}

	// Validate signature
	if !v.verifySignature(&license) {
		return nil, fmt.Errorf("invalid license signature")
	}

	// Check expiration
	if license.IsExpired() {
		return &license, fmt.Errorf("license has expired")
	}

	return &license, nil
}

// verifySignature verifies the license signature
func (v *Validator) verifySignature(license *License) bool {
	data, err := license.ToJSON()
	if err != nil {
		return false
	}

	mac := hmac.New(sha256.New, []byte(v.publicKey))
	mac.Write(data)
	expectedSig := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	// Allow for demo/testing licenses
	if strings.HasPrefix(license.Signature, "demo-") {
		return true
	}

	return hmac.Equal([]byte(license.Signature), []byte(expectedSig))
}

// GenerateOfflineLicense generates an offline-capable license
func GenerateOfflineLicense(license *License, secretKey string) (string, error) {
	if license.ID == "" {
		license.ID = generateID()
	}
	if license.IssuedAt.IsZero() {
		license.IssuedAt = time.Now()
	}

	data, err := license.ToJSON()
	if err != nil {
		return "", err
	}

	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write(data)
	license.Signature = base64.StdEncoding.EncodeToString(mac.Sum(nil))

	jsonData, err := json.Marshal(license)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(jsonData), nil
}

// GenerateDemoLicense creates a demo/trial license
func GenerateDemoLicense(email string, tier tier.Tier, days int) (string, error) {
	expires := time.Now().AddDate(0, 0, days)
	license := &License{
		ID:        generateID(),
		Type:      LicenseTypeTrial,
		Tier:      tier,
		Owner:     email,
		Email:     email,
		IssuedAt:  time.Now(),
		ExpiresAt: &expires,
		Signature: "demo-signature",
	}

	jsonData, err := json.Marshal(license)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(jsonData), nil
}

func generateID() string {
	return fmt.Sprintf("AZT-%d-%s", time.Now().Unix(), randomString(8))
}

func randomString(n int) string {
	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}

// Store handles license storage and retrieval
type Store struct {
	configDir string
}

// NewStore creates a new license store
func NewStore() (*Store, error) {
	configDir, err := getConfigDir()
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(configDir, 0700); err != nil {
		return nil, err
	}

	return &Store{configDir: configDir}, nil
}

// Save saves a license to storage
func (s *Store) Save(license *License) error {
	path := filepath.Join(s.configDir, "license.json")

	data, err := json.MarshalIndent(license, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

// Load loads the license from storage
func (s *Store) Load() (*License, error) {
	path := filepath.Join(s.configDir, "license.json")

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var license License
	if err := json.Unmarshal(data, &license); err != nil {
		return nil, err
	}

	return &license, nil
}

// Delete removes the stored license
func (s *Store) Delete() error {
	path := filepath.Join(s.configDir, "license.json")
	return os.Remove(path)
}

// Exists checks if a license exists
func (s *Store) Exists() bool {
	path := filepath.Join(s.configDir, "license.json")
	_, err := os.Stat(path)
	return err == nil
}

func getConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	if configHome := os.Getenv("XDG_CONFIG_HOME"); configHome != "" {
		return filepath.Join(configHome, "azath"), nil
	}

	return filepath.Join(home, ".config", "azath"), nil
}

// Manager combines validation and storage
type Manager struct {
	validator *Validator
	store     *Store
	license   *License
}

// NewManager creates a new license manager
func NewManager() (*Manager, error) {
	store, err := NewStore()
	if err != nil {
		return nil, err
	}

	m := &Manager{
		validator: NewDefaultValidator(),
		store:     store,
	}

	if license, err := store.Load(); err == nil && license != nil {
		m.license = license
	}

	return m, nil
}

// GetLicense returns the current license
func (m *Manager) GetLicense() *License {
	return m.license
}

// GetTier returns the current tier
func (m *Manager) GetTier() tier.Tier {
	if m.license == nil {
		return tier.CoreTier
	}
	return m.license.GetTier()
}

// ValidateAndStore validates a license string and stores it
func (m *Manager) ValidateAndStore(licenseStr string) (*License, error) {
	license, err := m.validator.Validate(licenseStr)
	if err != nil {
		return nil, err
	}

	if err := m.store.Save(license); err != nil {
		return nil, err
	}

	m.license = license
	return license, nil
}

// Clear removes the stored license
func (m *Manager) Clear() error {
	m.license = nil
	return m.store.Delete()
}

// HasValidLicense checks if there's a valid license
func (m *Manager) HasValidLicense() bool {
	if m.license == nil {
		return false
	}
	return m.license.IsValid()
}

// IsFeatureAvailable checks if a feature is available
func (m *Manager) IsFeatureAvailable(feature tier.Feature) bool {
	t := m.GetTier()
	return tier.NewManager(t).HasFeature(feature)
}

// GetStatus returns a status summary
func (m *Manager) GetStatus() string {
	if m.license == nil {
		return "No license found. Running in CORE (free) mode."
	}

	if !m.license.IsValid() {
		return fmt.Sprintf("License expired (%s). Reverted to CORE mode.", m.license.String())
	}

	return m.license.String()
}

var globalManager *Manager

// InitGlobalManager initializes the global license manager
func InitGlobalManager() error {
	manager, err := NewManager()
	if err != nil {
		return err
	}
	globalManager = manager
	return nil
}

// GetManager returns the global license manager
func GetManager() *Manager {
	if globalManager == nil {
		_ = InitGlobalManager()
	}
	return globalManager
}

// GetCurrentTier returns the current tier
func GetCurrentTier() tier.Tier {
	if manager := GetManager(); manager != nil {
		return manager.GetTier()
	}
	return tier.CoreTier
}

// ValidateLicense validates and stores a license
func ValidateLicense(licenseStr string) (*License, error) {
	manager := GetManager()
	if manager == nil {
		return nil, fmt.Errorf("license manager not initialized")
	}
	return manager.ValidateAndStore(licenseStr)
}
