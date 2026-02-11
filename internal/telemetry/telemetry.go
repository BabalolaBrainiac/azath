// Package telemetry provides anonymous usage telemetry for Azath.
//
// Privacy is paramount:
//   - All data collection is OPT-IN only
//   - No source code content is ever transmitted
//   - No file paths are transmitted (only hashed identifiers)
//   - No secrets or findings content is transmitted
//   - Only aggregate statistics are collected
//
// Collected data includes:
//   - Azath version and tier level
//   - Scan statistics (files scanned, patterns matched, duration)
//   - Feature usage (which features are enabled/used)
//   - Error rates (crash counts, not error messages)
//   - Platform information (OS, architecture)
//
// Example usage:
//
//	// Initialize telemetry (opt-in)
//	if telemetry.IsEnabled() {
//	    telemetry.Initialize(telemetry.Config{
//	        Enabled: true,
//	        Endpoint: "https://telemetry.azath.sh",
//	    })
//	    defer telemetry.Shutdown()
//	}
//
//	// Record events
//	telemetry.RecordEvent("scan_completed", telemetry.Fields{
//	    "files_scanned": 100,
//	    "findings": 5,
//	    "duration_ms": 500,
//	})
package telemetry

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// Config configures telemetry collection
type Config struct {
	// Enabled controls whether telemetry is active
	// This must be explicitly set to true - telemetry is opt-in
	Enabled bool

	// Endpoint is the telemetry collection endpoint
	Endpoint string

	// APIKey for authentication (if required)
	APIKey string

	// BatchSize is the maximum number of events to queue before sending
	BatchSize int

	// FlushInterval is how often to send events
	FlushInterval time.Duration

	// Version of the application
	Version string

	// Tier of the application (core/pro/enterprise)
	Tier string
}

// DefaultConfig returns sensible defaults with telemetry disabled
func DefaultConfig() Config {
	return Config{
		Enabled:       false,
		Endpoint:      "https://telemetry.azath.sh/v1/events",
		BatchSize:     100,
		FlushInterval: 5 * time.Minute,
		Version:       "unknown",
		Tier:          "core",
	}
}

// ConfigFromEnvironment creates config from environment variables
// Recognized variables:
//   - AZATH_TELEMETRY_ENABLED: "true" to enable
//   - AZATH_TELEMETRY_ENDPOINT: Custom endpoint URL
//   - AZATH_TELEMETRY_API_KEY: API key for authentication
func ConfigFromEnvironment(version, tier string) Config {
	config := DefaultConfig()
	config.Version = version
	config.Tier = tier

	if os.Getenv("AZATH_TELEMETRY_ENABLED") == "true" {
		config.Enabled = true
	}

	if endpoint := os.Getenv("AZATH_TELEMETRY_ENDPOINT"); endpoint != "" {
		config.Endpoint = endpoint
	}

	if apiKey := os.Getenv("AZATH_TELEMETRY_API_KEY"); apiKey != "" {
		config.APIKey = apiKey
	}

	return config
}

// Client manages telemetry collection and transmission
type Client struct {
	config     Config
	enabled    atomic.Bool
	events     chan Event
	wg         sync.WaitGroup
	stopChan   chan struct{}
	sessionID  string
	startTime  time.Time
	httpClient *http.Client

	// Counters for statistics (using atomic.Uint64 for compatibility)
	scansCompleted atomic.Uint64
	scansFailed    atomic.Uint64
	filesScanned   atomic.Uint64
	secretsFound   atomic.Uint64
}

// Event represents a telemetry event
type Event struct {
	Name      string                 `json:"name"`
	Timestamp time.Time              `json:"timestamp"`
	SessionID string                 `json:"session_id"`
	Version   string                 `json:"version"`
	Tier      string                 `json:"tier"`
	Platform  PlatformInfo           `json:"platform"`
	Fields    map[string]interface{} `json:"fields"`
}

// PlatformInfo describes the runtime environment
type PlatformInfo struct {
	OS           string `json:"os"`
	Architecture string `json:"arch"`
	GoVersion    string `json:"go_version"`
}

// Fields represents custom event fields
type Fields map[string]interface{}

// Global client instance
var (
	globalClient     *Client
	globalClientMu   sync.RWMutex
	globalClientOnce sync.Once
)

// Initialize sets up the telemetry client
// Must be called before any other telemetry functions
func Initialize(config Config) error {
	if !config.Enabled {
		return nil
	}

	globalClientOnce.Do(func() {
		globalClient = &Client{
			config:     config,
			events:     make(chan Event, config.BatchSize*2),
			stopChan:   make(chan struct{}),
			sessionID:  generateSessionID(),
			startTime:  time.Now(),
			httpClient: &http.Client{Timeout: 10 * time.Second},
		}
		globalClient.enabled.Store(true)

		// Start background flusher
		globalClient.wg.Add(1)
		go globalClient.flusher()

		// Record session start
		globalClient.RecordEvent("session_start", Fields{
			"endpoint": config.Endpoint,
		})
	})

	return nil
}

// Shutdown gracefully shuts down telemetry
func Shutdown() error {
	globalClientMu.RLock()
	client := globalClient
	globalClientMu.RUnlock()

	if client == nil || !client.enabled.Load() {
		return nil
	}

	// Record session end
	client.RecordEvent("session_end", Fields{
		"duration_ms": time.Since(client.startTime).Milliseconds(),
	})

	// Flush remaining events
	client.flush()

	// Stop the flusher
	close(client.stopChan)
	client.wg.Wait()

	client.enabled.Store(false)
	return nil
}

// IsEnabled returns whether telemetry is enabled
func IsEnabled() bool {
	globalClientMu.RLock()
	client := globalClient
	globalClientMu.RUnlock()

	return client != nil && client.enabled.Load()
}

// RecordEvent records a telemetry event
func RecordEvent(name string, fields Fields) {
	globalClientMu.RLock()
	client := globalClient
	globalClientMu.RUnlock()

	if client == nil || !client.enabled.Load() {
		return
	}

	client.RecordEvent(name, fields)
}

// RecordEvent records an event to the client
func (c *Client) RecordEvent(name string, fields Fields) {
	if !c.enabled.Load() {
		return
	}

	event := Event{
		Name:      name,
		Timestamp: time.Now(),
		SessionID: c.sessionID,
		Version:   c.config.Version,
		Tier:      c.config.Tier,
		Platform: PlatformInfo{
			OS:           runtime.GOOS,
			Architecture: runtime.GOARCH,
			GoVersion:    runtime.Version(),
		},
		Fields: sanitizeFields(fields),
	}

	select {
	case c.events <- event:
		// Event queued successfully
	default:
		// Channel full, drop the event
		// This prevents blocking the application
	}
}

// RecordScan records scan completion metrics
func RecordScan(filesScanned, secretsFound int, duration time.Duration, success bool) {
	globalClientMu.RLock()
	client := globalClient
	globalClientMu.RUnlock()

	if client == nil || !client.enabled.Load() {
		return
	}

	if success {
		client.scansCompleted.Add(1)
	} else {
		client.scansFailed.Add(1)
	}
	client.filesScanned.Add(uint64(filesScanned))
	client.secretsFound.Add(uint64(secretsFound))

	client.RecordEvent("scan_completed", Fields{
		"files_scanned": filesScanned,
		"secrets_found": secretsFound,
		"duration_ms":   duration.Milliseconds(),
		"success":       success,
	})
}

// RecordFeatureUse records that a feature was used
func RecordFeatureUse(featureName string) {
	RecordEvent("feature_used", Fields{
		"feature": featureName,
	})
}

// RecordError records an error occurrence (without sensitive details)
func RecordError(errorType string) {
	RecordEvent("error_occurred", Fields{
		"error_type": errorType,
	})
}

// GetStats returns aggregated statistics
func GetStats() Stats {
	globalClientMu.RLock()
	client := globalClient
	globalClientMu.RUnlock()

	if client == nil {
		return Stats{}
	}

	return Stats{
		ScansCompleted:  int64(client.scansCompleted.Load()),
		ScansFailed:     int64(client.scansFailed.Load()),
		FilesScanned:    int64(client.filesScanned.Load()),
		SecretsFound:    int64(client.secretsFound.Load()),
		SessionDuration: time.Since(client.startTime),
	}
}

// Stats represents aggregated telemetry statistics
type Stats struct {
	ScansCompleted  int64
	ScansFailed     int64
	FilesScanned    int64
	SecretsFound    int64
	SessionDuration time.Duration
}

// flusher periodically sends events to the server
func (c *Client) flusher() {
	defer c.wg.Done()

	ticker := time.NewTicker(c.config.FlushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-c.stopChan:
			return
		case <-ticker.C:
			c.flush()
		}
	}
}

// flush sends queued events to the telemetry endpoint
func (c *Client) flush() {
	var batch []Event

	// Drain the channel up to batch size
	drainCount := 0
	for drainCount < c.config.BatchSize {
		select {
		case event := <-c.events:
			batch = append(batch, event)
			drainCount++
		default:
			// No more events immediately available
			goto send
		}
	}

send:
	if len(batch) == 0 {
		return
	}

	// Send the batch (non-blocking)
	go c.sendBatch(batch)
}

// sendBatch transmits a batch of events to the server
func (c *Client) sendBatch(batch []Event) {
	data, err := json.Marshal(batch)
	if err != nil {
		// Don't retry - malformed data won't become valid
		return
	}

	req, err := http.NewRequest("POST", c.config.Endpoint, &buffer{data: data})
	if err != nil {
		return
	}

	req.Header.Set("Content-Type", "application/json")
	if c.config.APIKey != "" {
		req.Header.Set("X-API-Key", c.config.APIKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// Network error - events are lost but that's acceptable for telemetry
		return
	}
	defer resp.Body.Close()

	// Consider non-2xx responses as failures but don't retry
	// Telemetry is best-effort
}

// generateSessionID creates a unique, anonymous session identifier
func generateSessionID() string {
	// Combine several sources to create a unique but anonymous ID
	data := fmt.Sprintf("%d-%d-%s", time.Now().UnixNano(), os.Getpid(), os.Getenv("AZATH_SESSION_SALT"))
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])[:16]
}

// sanitizeFields removes potentially sensitive data from fields
func sanitizeFields(fields Fields) map[string]interface{} {
	sanitized := make(map[string]interface{}, len(fields))

	for key, value := range fields {
		// Skip fields with sensitive names
		if isSensitiveField(key) {
			continue
		}

		// Hash string values that might contain paths
		if str, ok := value.(string); ok {
			if looksLikePath(key) {
				sanitized[key] = hashString(str)
				continue
			}
		}

		sanitized[key] = value
	}

	return sanitized
}

// isSensitiveField checks if a field name suggests sensitive content
func isSensitiveField(key string) bool {
	sensitive := []string{
		"password", "secret", "token", "key", "auth", "credential",
		"api_key", "private", "certificate", "cert",
	}

	lowerKey := toLower(key)
	for _, s := range sensitive {
		if lowerKey == s {
			return true
		}
	}
	return false
}

// looksLikePath checks if a field key suggests it's a file path
func looksLikePath(key string) bool {
	pathFields := []string{
		"path", "file", "directory", "dir", "filename", "filepath",
	}

	for _, p := range pathFields {
		if key == p {
			return true
		}
	}
	return false
}

// hashString creates a one-way hash of a string
func hashString(s string) string {
	hash := sha256.Sum256([]byte(s))
	return hex.EncodeToString(hash[:])[:16]
}

// buffer type for reusing in HTTP requests
type buffer struct {
	data []byte
	pos  int
}

func (b *buffer) Read(p []byte) (n int, err error) {
	if b.pos >= len(b.data) {
		return 0, fmt.Errorf("EOF")
	}
	n = copy(p, b.data[b.pos:])
	b.pos += n
	return n, nil
}

// toLower converts a string to lowercase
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

// OptInPrompt returns a user-friendly message explaining telemetry
func OptInPrompt() string {
	return `Help improve Azath by enabling anonymous usage telemetry.

What we collect:
  - Feature usage statistics (which commands you run)
  - Performance metrics (scan duration, files processed)
  - Error counts (not error messages or stack traces)
  - Platform info (OS, architecture - no identifying information)

What we NEVER collect:
  - Your source code or file contents
  - File paths or repository names
  - Secret values or detection results
  - Personal information

Enable telemetry: export AZATH_TELEMETRY_ENABLED=true
`
}
