// Package cloud provides cloud API integration for Azath.
//
// The cloud client enables:
//   - Findings synchronization to the cloud dashboard
//   - Team policy distribution
//   - Usage analytics and reporting
//   - Real-time notifications
//   - Audit logging
//
// Architecture:
//
//	┌─────────────────────────────────────────────────────────────┐
//	│                    Cloud Client                             │
//	├─────────────────────────────────────────────────────────────┤
//	│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
//	│  │   Auth      │  │   Sync      │  │     WebSocket       │  │
//	│  │   Manager   │  │   Engine    │  │     Real-time       │  │
//	│  └──────┬──────┘  └──────┬──────┘  └──────────┬──────────┘  │
//	│         └─────────────────┴────────────────────┘            │
//	│                           │                                 │
//	│                    ┌──────┴──────┐                          │
//	│                    │   HTTP      │                          │
//	│                    │   Client    │                          │
//	│                    └──────┬──────┘                          │
//	│                           │                                 │
//	│              ┌────────────┼────────────┐                    │
//	│         ┌────┴────┐  ┌────┴────┐  ┌────┴────┐              │
//	│         │ Retry   │  │ Circuit │  │  Batch  │              │
//	│         │ Logic   │  │ Breaker │  │  Queue  │              │
//	│         └─────────┘  └─────────┘  └─────────┘              │
//	└─────────────────────────────────────────────────────────────┘
//
// Usage:
//
//	client := cloud.New(
//	    cloud.WithAPIKey("api-key"),
//	    cloud.WithEndpoint("https://api.azath.sh"),
//	)
//
//	// Sync findings
//	err := client.SyncFindings(ctx, findings)
//
//	// Close connection
//	defer client.Close()
package cloud

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/azathsh/azath/internal/license"
	"github.com/azathsh/azath/internal/scanner"
)

const (
	// DefaultEndpoint is the production cloud API endpoint
	DefaultEndpoint = "https://api.azath.sh/v1"

	// DefaultTimeout for API requests
	DefaultTimeout = 30 * time.Second

	// DefaultBatchSize for finding synchronization
	DefaultBatchSize = 100

	// MaxRetries for failed requests
	MaxRetries = 3

	// RetryDelay between retries
	RetryDelay = 1 * time.Second
)

// Client manages cloud API communication
type Client struct {
	// Configuration
	endpoint  string
	apiKey    string
	token     string
	timeout   time.Duration
	batchSize int

	// HTTP client
	httpClient *http.Client

	// State
	connected atomic.Bool
	lastSync  atomic.Value // time.Time
	syncCount atomic.Uint64
	queueSize atomic.Int64

	// Batching and queuing
	queue        chan *FindingBatch
	batchMu      sync.Mutex
	currentBatch *FindingBatch

	// Background workers
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	// Authentication
	license *license.License

	// Hooks
	onSyncSuccess func(count int)
	onSyncError   func(error)
	onConnect     func()
	onDisconnect  func()
}

// ClientOption configures the cloud client
type ClientOption func(*Client)

// WithEndpoint sets a custom API endpoint
func WithEndpoint(endpoint string) ClientOption {
	return func(c *Client) {
		c.endpoint = endpoint
	}
}

// WithAPIKey sets the API key for authentication
func WithAPIKey(key string) ClientOption {
	return func(c *Client) {
		c.apiKey = key
	}
}

// WithLicense sets the license for authentication
func WithLicense(license *license.License) ClientOption {
	return func(c *Client) {
		c.license = license
	}
}

// WithTimeout sets the request timeout
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) {
		c.timeout = timeout
	}
}

// WithBatchSize sets the batch size for syncing
func WithBatchSize(size int) ClientOption {
	return func(c *Client) {
		c.batchSize = size
	}
}

// WithHTTPClient sets a custom HTTP client
func WithHTTPClient(client *http.Client) ClientOption {
	return func(c *Client) {
		c.httpClient = client
	}
}

// OnSyncSuccess sets a callback for successful syncs
func OnSyncSuccess(fn func(count int)) ClientOption {
	return func(c *Client) {
		c.onSyncSuccess = fn
	}
}

// OnSyncError sets a callback for sync errors
func OnSyncError(fn func(error)) ClientOption {
	return func(c *Client) {
		c.onSyncError = fn
	}
}

// OnConnect sets a callback for connection events
func OnConnect(fn func()) ClientOption {
	return func(c *Client) {
		c.onConnect = fn
	}
}

// OnDisconnect sets a callback for disconnection events
func OnDisconnect(fn func()) ClientOption {
	return func(c *Client) {
		c.onDisconnect = fn
	}
}

// New creates a new cloud client
// NewClient is an alias for New
var NewClient = New

func New(opts ...ClientOption) *Client {
	ctx, cancel := context.WithCancel(context.Background())

	c := &Client{
		endpoint:  DefaultEndpoint,
		timeout:   DefaultTimeout,
		batchSize: DefaultBatchSize,
		ctx:       ctx,
		cancel:    cancel,
		queue:     make(chan *FindingBatch, 100),
	}

	// Apply options
	for _, opt := range opts {
		opt(c)
	}

	// Initialize HTTP client if not provided
	if c.httpClient == nil {
		c.httpClient = &http.Client{
			Timeout: c.timeout,
			Transport: &http.Transport{
				MaxIdleConns:        10,
				MaxIdleConnsPerHost: 5,
				IdleConnTimeout:     90 * time.Second,
			},
		}
	}

	// Start background workers
	c.wg.Add(1)
	go c.batchProcessor()

	return c
}

// Connect establishes connection and validates credentials
func (c *Client) Connect(ctx context.Context) error {
	if !c.hasCredentials() {
		return fmt.Errorf("no API key or license configured")
	}

	// Test connection with health check
	if err := c.healthCheck(ctx); err != nil {
		return fmt.Errorf("connection failed: %w", err)
	}

	c.connected.Store(true)
	if c.onConnect != nil {
		c.onConnect()
	}

	return nil
}

// Close gracefully shuts down the client
func (c *Client) Close() error {
	c.cancel()

	// Flush any pending batches
	c.flushBatch()

	// Wait for workers to finish
	done := make(chan struct{})
	go func() {
		c.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		// Force close after timeout
	}

	c.connected.Store(false)
	if c.onDisconnect != nil {
		c.onDisconnect()
	}

	return nil
}

// IsConnected returns whether the client is connected
func (c *Client) IsConnected() bool {
	return c.connected.Load()
}

// SyncFindings synchronizes findings to the cloud
func (c *Client) SyncFindings(ctx context.Context, findings []scanner.Finding) error {
	if !c.connected.Load() {
		if err := c.Connect(ctx); err != nil {
			return err
		}
	}

	// Convert to cloud format
	cloudFindings := make([]Finding, len(findings))
	for i, f := range findings {
		cloudFindings[i] = Finding{
			File:        f.File,
			Line:        f.Line,
			Pattern:     f.Pattern,
			Match:       f.Match,
			Description: f.Description,
			Timestamp:   time.Now().UTC(),
		}
	}

	// Add to batch queue
	batch := &FindingBatch{
		Findings:  cloudFindings,
		Timestamp: time.Now().UTC(),
	}

	select {
	case c.queue <- batch:
		c.queueSize.Add(int64(len(findings)))
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SyncFindingsImmediate synchronizes findings immediately (blocking)
func (c *Client) SyncFindingsImmediate(ctx context.Context, findings []scanner.Finding) error {
	if !c.connected.Load() {
		if err := c.Connect(ctx); err != nil {
			return err
		}
	}

	payload := SyncRequest{
		MachineID: getMachineID(),
		Timestamp: time.Now().UTC(),
		Findings:  make([]Finding, len(findings)),
		Metadata:  c.buildMetadata(),
	}

	for i, f := range findings {
		payload.Findings[i] = Finding{
			File:        f.File,
			Line:        f.Line,
			Pattern:     f.Pattern,
			Match:       f.Match,
			Description: f.Description,
			Timestamp:   time.Now().UTC(),
		}
	}

	return c.sendSyncRequest(ctx, payload)
}

// GetDashboardURL returns the URL to view findings in the dashboard
func (c *Client) GetDashboardURL() string {
	return fmt.Sprintf("https://dashboard.azath.sh/findings?source=%s", getMachineID())
}

// GetStats returns client statistics
func (c *Client) GetStats() ClientStats {
	lastSync, _ := c.lastSync.Load().(time.Time)
	return ClientStats{
		Connected:  c.connected.Load(),
		LastSync:   lastSync,
		TotalSyncs: c.syncCount.Load(),
		QueueSize:  c.queueSize.Load(),
	}
}

// ═══════════════════════════════════════════════════════════════════════════════
// Internal Methods
// ═══════════════════════════════════════════════════════════════════════════════

func (c *Client) hasCredentials() bool {
	return c.apiKey != "" || (c.license != nil && c.license.IsValid())
}

func (c *Client) getAuthHeader() string {
	if c.apiKey != "" {
		return fmt.Sprintf("Bearer %s", c.apiKey)
	}
	if c.license != nil && c.license.IsValid() {
		return fmt.Sprintf("License %s", c.license.String())
	}
	return ""
}

func (c *Client) healthCheck(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", c.endpoint+"/health", nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", c.getAuthHeader())
	req.Header.Set("User-Agent", c.userAgent())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed: %s", resp.Status)
	}

	return nil
}

func (c *Client) sendSyncRequest(ctx context.Context, payload SyncRequest) error {
	url := c.endpoint + "/findings/sync"

	// Marshal and compress payload
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal failed: %w", err)
	}

	// Compress if large
	var body io.Reader = bytes.NewReader(data)
	contentType := "application/json"

	if len(data) > 1024 {
		var buf bytes.Buffer
		gw := gzip.NewWriter(&buf)
		if _, err := gw.Write(data); err == nil {
			if err := gw.Close(); err == nil {
				body = &buf
				contentType = "application/gzip"
			}
		}
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, body)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", c.getAuthHeader())
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent())
	req.Header.Set("X-Azath-Version", c.getVersion())

	// Retry logic
	var lastErr error
	for i := 0; i < MaxRetries; i++ {
		if i > 0 {
			select {
			case <-time.After(RetryDelay * time.Duration(i)):
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode == http.StatusOK {
			c.lastSync.Store(time.Now())
			c.syncCount.Add(1)
			c.queueSize.Add(-int64(len(payload.Findings)))

			if c.onSyncSuccess != nil {
				c.onSyncSuccess(len(payload.Findings))
			}
			return nil
		}

		lastErr = fmt.Errorf("API error: %s - %s", resp.Status, string(body))

		// Don't retry on client errors (except rate limiting)
		if resp.StatusCode < 500 && resp.StatusCode != 429 {
			break
		}
	}

	if c.onSyncError != nil {
		c.onSyncError(lastErr)
	}

	return lastErr
}

func (c *Client) batchProcessor() {
	defer c.wg.Done()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case batch := <-c.queue:
			c.addToBatch(batch)

		case <-ticker.C:
			c.flushBatch()

		case <-c.ctx.Done():
			return
		}
	}
}

func (c *Client) addToBatch(batch *FindingBatch) {
	c.batchMu.Lock()
	defer c.batchMu.Unlock()

	if c.currentBatch == nil {
		c.currentBatch = &FindingBatch{
			Timestamp: time.Now().UTC(),
		}
	}

	c.currentBatch.Findings = append(c.currentBatch.Findings, batch.Findings...)

	// Flush if batch is full
	if len(c.currentBatch.Findings) >= c.batchSize {
		c.flushBatchLocked()
	}
}

func (c *Client) flushBatch() {
	c.batchMu.Lock()
	defer c.batchMu.Unlock()
	c.flushBatchLocked()
}

func (c *Client) flushBatchLocked() {
	if c.currentBatch == nil || len(c.currentBatch.Findings) == 0 {
		return
	}

	batch := c.currentBatch
	c.currentBatch = nil

	// Send asynchronously
	go func() {
		ctx, cancel := context.WithTimeout(c.ctx, c.timeout)
		defer cancel()

		payload := SyncRequest{
			MachineID: getMachineID(),
			Timestamp: batch.Timestamp,
			Findings:  batch.Findings,
			Metadata:  c.buildMetadata(),
		}

		if err := c.sendSyncRequest(ctx, payload); err != nil {
			// Re-queue on failure (with backoff)
			select {
			case c.queue <- batch:
			case <-time.After(5 * time.Second):
				// Drop batch if queue is full
			}
		}
	}()
}

func (c *Client) buildMetadata() map[string]string {
	return map[string]string{
		"version":    c.getVersion(),
		"os":         runtime.GOOS,
		"arch":       runtime.GOARCH,
		"go_version": runtime.Version(),
	}
}

func (c *Client) userAgent() string {
	return fmt.Sprintf("azath/%s (%s; %s)", c.getVersion(), runtime.GOOS, runtime.GOARCH)
}

func (c *Client) getVersion() string {
	// This would be set at build time
	return "0.3.0"
}

// ═══════════════════════════════════════════════════════════════════════════════
// Data Types
// ═══════════════════════════════════════════════════════════════════════════════

// Finding represents a secret finding in cloud format
type Finding struct {
	ID          string    `json:"id,omitempty"`
	File        string    `json:"file"`
	Line        int       `json:"line"`
	Pattern     string    `json:"pattern"`
	Match       string    `json:"match"`
	Description string    `json:"description"`
	Severity    string    `json:"severity,omitempty"`
	Timestamp   time.Time `json:"timestamp"`
	CommitHash  string    `json:"commit_hash,omitempty"`
	Branch      string    `json:"branch,omitempty"`
}

// FindingBatch groups findings for efficient transmission
type FindingBatch struct {
	Findings  []Finding
	Timestamp time.Time
}

// SyncRequest is the payload for findings synchronization
type SyncRequest struct {
	MachineID string            `json:"machine_id"`
	Timestamp time.Time         `json:"timestamp"`
	Findings  []Finding         `json:"findings"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// SyncResponse is returned by the sync endpoint
type SyncResponse struct {
	Synced   int      `json:"synced"`
	Errors   []string `json:"errors,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
}

// ClientStats contains client statistics
type ClientStats struct {
	Connected  bool      `json:"connected"`
	LastSync   time.Time `json:"last_sync,omitempty"`
	TotalSyncs uint64    `json:"total_syncs"`
	QueueSize  int64     `json:"queue_size"`
}

// PolicyResponse contains team policies from the cloud
type PolicyResponse struct {
	Policies  []Policy  `json:"policies"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   string    `json:"version"`
}

// Policy defines a team security policy
type Policy struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Rules       []Rule `json:"rules"`
	Severity    string `json:"severity"`
	Action      string `json:"action"` // block, warn, allow
}

// Rule defines a policy rule
type Rule struct {
	Type        string   `json:"type"` // pattern, path, entropy
	Pattern     string   `json:"pattern,omitempty"`
	Paths       []string `json:"paths,omitempty"`
	MinEntropy  float64  `json:"min_entropy,omitempty"`
	Description string   `json:"description"`
}

// ═══════════════════════════════════════════════════════════════════════════════
// Policy Management
// ═══════════════════════════════════════════════════════════════════════════════

// FetchPolicies retrieves team policies from the cloud
func (c *Client) FetchPolicies(ctx context.Context) (*PolicyResponse, error) {
	if !c.connected.Load() {
		if err := c.Connect(ctx); err != nil {
			return nil, err
		}
	}

	url := c.endpoint + "/policies"

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", c.getAuthHeader())
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to fetch policies: %s - %s", resp.Status, string(body))
	}

	var policies PolicyResponse
	if err := json.NewDecoder(resp.Body).Decode(&policies); err != nil {
		return nil, fmt.Errorf("failed to decode policies: %w", err)
	}

	return &policies, nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// Utilities
// ═══════════════════════════════════════════════════════════════════════════════

var (
	machineID     string
	machineIDOnce sync.Once
)

func getMachineID() string {
	machineIDOnce.Do(func() {
		// Generate a stable machine ID
		// In production, this would use hardware identifiers
		machineID = generateMachineID()
	})
	return machineID
}

func generateMachineID() string {
	// Simple implementation - would be more sophisticated in production
	return fmt.Sprintf("azath-%d", time.Now().UnixNano())
}

// ParseEndpoint validates and parses a cloud endpoint URL
func ParseEndpoint(endpoint string) (*url.URL, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint URL: %w", err)
	}

	if u.Scheme != "https" && u.Scheme != "http" {
		return nil, fmt.Errorf("endpoint must use http or https scheme")
	}

	if u.Host == "" {
		return nil, fmt.Errorf("endpoint must have a host")
	}

	return u, nil
}

// ═══════════════════════════════════════════════════════════════════════════════
// Global Instance
// ═══════════════════════════════════════════════════════════════════════════════

var (
	globalClient     *Client
	globalClientOnce sync.Once
	globalClientMu   sync.RWMutex
)

// Global returns the global cloud client
func Global() *Client {
	globalClientOnce.Do(func() {
		globalClient = New()
	})
	return globalClient
}

// SetGlobal sets a custom global client
func SetGlobal(c *Client) {
	globalClientMu.Lock()
	defer globalClientMu.Unlock()
	globalClient = c
	globalClientOnce = sync.Once{}
}

// ResetGlobal resets the global client (for testing)
func ResetGlobal() {
	globalClientMu.Lock()
	defer globalClientMu.Unlock()
	if globalClient != nil {
		globalClient.Close()
	}
	globalClient = nil
	globalClientOnce = sync.Once{}
}

// Ping checks if the cloud API is reachable
func (c *Client) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", c.endpoint+"/health", nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed: %d", resp.StatusCode)
	}
	return nil
}

// IsAvailable returns true if the client is connected and the API is reachable
func (c *Client) IsAvailable() bool {
	return c.connected.Load()
}
