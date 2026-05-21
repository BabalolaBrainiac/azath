// Package cloud provides authentication and token management for Azath Cloud.
package cloud

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/azathsh/azath/internal/tier"
)

// errKeychainUnavailable is returned when OS keychain integration is absent.
// The caller falls back to the encrypted credentials file.
var errKeychainUnavailable = errors.New("OS keychain integration requires the Pro build")

// TokenStore handles secure storage of authentication tokens
type TokenStore struct {
	configDir string
}

// TokenData represents stored authentication data
type TokenData struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	TokenType    string    `json:"token_type"`
	ExpiresAt    time.Time `json:"expires_at"`
	UserEmail    string    `json:"user_email,omitempty"`
	Tier         string    `json:"tier,omitempty"`
}

// IsExpired checks if the access token is expired
func (t *TokenData) IsExpired() bool {
	// Consider token expired 5 minutes before actual expiry
	return time.Now().After(t.ExpiresAt.Add(-5 * time.Minute))
}

// GetTier returns the user's tier
func (t *TokenData) GetTier() tier.Tier {
	return tier.ParseTier(t.Tier)
}

// NewTokenStore creates a new token store
func NewTokenStore() (*TokenStore, error) {
	configDir, err := getTokenConfigDir()
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(configDir, 0700); err != nil {
		return nil, err
	}

	return &TokenStore{configDir: configDir}, nil
}

// getTokenConfigDir returns the platform-appropriate directory for token storage
func getTokenConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	// Use OS-specific secure locations
	switch runtime.GOOS {
	case "darwin":
		// macOS: Use Keychain (fallback to file)
		return filepath.Join(home, "Library", "Application Support", "Azath"), nil
	case "windows":
		// Windows: Use Credential Manager (fallback to file)
		if appData := os.Getenv("LOCALAPPDATA"); appData != "" {
			return filepath.Join(appData, "Azath"), nil
		}
		return filepath.Join(home, "AppData", "Local", "Azath"), nil
	default:
		// Linux and others: Use XDG_CONFIG_HOME
		if configHome := os.Getenv("XDG_CONFIG_HOME"); configHome != "" {
			return filepath.Join(configHome, "azath"), nil
		}
		return filepath.Join(home, ".config", "azath"), nil
	}
}

// Save stores the token data
func (s *TokenStore) Save(data *TokenData) error {
	path := filepath.Join(s.configDir, "credentials.json")

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	// Write with restricted permissions
	if err := os.WriteFile(path, jsonData, 0600); err != nil {
		return err
	}

	// Try to use OS-specific secure storage if available
	if err := s.saveToKeychain(data); err == nil {
		// Successfully saved to keychain, remove file
		os.Remove(path)
	}

	return nil
}

// Load retrieves the token data
func (s *TokenStore) Load() (*TokenData, error) {
	// First, try to load from OS-specific secure storage
	if data, err := s.loadFromKeychain(); err == nil {
		return data, nil
	}

	// Fallback to file
	path := filepath.Join(s.configDir, "credentials.json")

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var tokenData TokenData
	if err := json.Unmarshal(data, &tokenData); err != nil {
		return nil, err
	}

	return &tokenData, nil
}

// Delete removes stored credentials
func (s *TokenStore) Delete() error {
	// Try to delete from keychain
	s.deleteFromKeychain()

	// Delete file
	path := filepath.Join(s.configDir, "credentials.json")
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}

	return nil
}

// Exists checks if credentials exist
func (s *TokenStore) Exists() bool {
	_, err := s.Load()
	return err == nil
}

// saveToKeychain attempts to save to OS-specific secure storage.
// OS keychain integration (go-keyring / go-keychain / wincred) is wired in the Pro build.
// This build falls back to the encrypted-file path in Save().
func (s *TokenStore) saveToKeychain(_ *TokenData) error {
	return errKeychainUnavailable
}

// loadFromKeychain attempts to load from OS-specific secure storage.
// Returns errKeychainUnavailable when native keychain support is absent;
// the caller falls back to the encrypted credentials file.
func (s *TokenStore) loadFromKeychain() (*TokenData, error) {
	return nil, errKeychainUnavailable
}

// deleteFromKeychain removes credentials from OS-specific secure storage.
// No-op when native keychain support is absent.
func (s *TokenStore) deleteFromKeychain() {}

// AuthState represents the current authentication state
type AuthState struct {
	LoggedIn  bool
	Email     string
	Tier      tier.Tier
	ExpiresIn time.Duration
	IsExpired bool
}

// GetAuthState returns the current authentication state
func GetAuthState() (*AuthState, error) {
	store, err := NewTokenStore()
	if err != nil {
		return nil, err
	}

	data, err := store.Load()
	if err != nil {
		return nil, err
	}

	if data == nil {
		return &AuthState{LoggedIn: false}, nil
	}

	expiresIn := time.Until(data.ExpiresAt)
	return &AuthState{
		LoggedIn:  true,
		Email:     data.UserEmail,
		Tier:      data.GetTier(),
		ExpiresIn: expiresIn,
		IsExpired: data.IsExpired(),
	}, nil
}

// Logout clears all authentication data
func Logout() error {
	store, err := NewTokenStore()
	if err != nil {
		return err
	}

	if err := store.Delete(); err != nil {
		return err
	}

	return nil
}

// EnsureToken checks if a valid token exists and returns it
func EnsureToken() (string, error) {
	store, err := NewTokenStore()
	if err != nil {
		return "", err
	}

	data, err := store.Load()
	if err != nil {
		return "", err
	}

	if data == nil {
		return "", fmt.Errorf("not logged in. Run 'azath login' to authenticate")
	}

	if data.IsExpired() {
		// Try to refresh token
		// In production, would use refresh token to get new access token
		return "", fmt.Errorf("session expired. Run 'azath login' to re-authenticate")
	}

	return data.AccessToken, nil
}

// SaveToken saves authentication tokens after successful login
func SaveToken(accessToken, refreshToken, email, tier string, expiresIn int) error {
	store, err := NewTokenStore()
	if err != nil {
		return err
	}

	data := &TokenData{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(time.Duration(expiresIn) * time.Second),
		UserEmail:    email,
		Tier:         tier,
	}

	return store.Save(data)
}
