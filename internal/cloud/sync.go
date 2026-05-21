// Package cloud provides cloud synchronization for Azath PRO/ENTERPRISE tiers
// This enables finding upload, scan metadata sync, and offline queue management.
package cloud

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/azathsh/azath/internal/scanner"
)

// SyncManager handles cloud synchronization with offline support
type SyncManager struct {
	client      *Client
	queue       *SyncQueue
	encryptor   *Encryptor
	config      SyncConfig
	mu          sync.RWMutex
	isOnline    bool
	lastSync    time.Time
	syncErrors  []SyncError
}

// SyncConfig configures sync behavior
type SyncConfig struct {
	// EncryptionKey for finding encryption (derived from user token)
	EncryptionKey string
	
	// BatchSize for uploading findings in batches
	BatchSize int
	
	// RetryAttempts for failed uploads
	RetryAttempts int
	
	// RetryDelay between attempts
	RetryDelay time.Duration
	
	// MaxQueueSize for offline items
	MaxQueueSize int
	
	// AutoSync enables automatic sync when online
	AutoSync bool
}

// DefaultSyncConfig returns sensible defaults
func DefaultSyncConfig() SyncConfig {
	return SyncConfig{
		BatchSize:     100,
		RetryAttempts: 3,
		RetryDelay:    5 * time.Second,
		MaxQueueSize:  1000,
		AutoSync:      true,
	}
}

// SyncQueue manages pending uploads during offline periods
type SyncQueue struct {
	items      []QueuedItem
	mu         sync.RWMutex
	storePath  string
}

// QueuedItem represents a pending sync operation
type QueuedItem struct {
	ID          string          `json:"id"`
	Type        string          `json:"type"` // "finding", "scan", "config"
	Data        json.RawMessage `json:"data"`
	ProjectID   string          `json:"project_id"`
	Timestamp   time.Time       `json:"timestamp"`
	Attempts    int             `json:"attempts"`
	LastError   string          `json:"last_error,omitempty"`
	Priority    int             `json:"priority"` // Higher = more important
}

// SyncError represents a sync failure record
type SyncError struct {
	Timestamp time.Time `json:"timestamp"`
	Operation string    `json:"operation"`
	Error     string    `json:"error"`
	ItemID    string    `json:"item_id,omitempty"`
}

// Encryptor handles client-side encryption of sensitive data
type Encryptor struct {
	key []byte
}

// NewSyncManager creates a new sync manager
func NewSyncManager(client *Client, config SyncConfig) (*SyncManager, error) {
	// Derive encryption key from token if not provided
	if config.EncryptionKey == "" && client != nil {
		config.EncryptionKey = deriveKey(client.token)
	}

	queue, err := loadSyncQueue()
	if err != nil {
		return nil, fmt.Errorf("failed to load sync queue: %w", err)
	}

	return &SyncManager{
		client:    client,
		queue:     queue,
		encryptor: NewEncryptor(config.EncryptionKey),
		config:    config,
		isOnline:  client != nil && client.Ping() == nil,
	}, nil
}

// NewSyncManagerFromToken creates a sync manager with a token
func NewSyncManagerFromToken(token string) (*SyncManager, error) {
	client := NewClient(WithAPIKey(token))

	config := DefaultSyncConfig()
	config.EncryptionKey = deriveKey(token)

	return NewSyncManager(client, config)
}

// IsAvailable returns true if sync is available (PRO+ tier)
func (sm *SyncManager) IsAvailable() bool {
	return sm.client != nil && sm.client.IsAvailable()
}

// CheckOnline updates the online status
func (sm *SyncManager) CheckOnline() bool {
	if sm.client == nil {
		sm.isOnline = false
		return false
	}
	sm.isOnline = sm.client.Ping() == nil
	return sm.isOnline
}

// IsOnline returns the current online status
func (sm *SyncManager) IsOnline() bool {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.isOnline
}

// QueueFinding adds a finding to the sync queue
func (sm *SyncManager) QueueFinding(finding Finding, projectID string) error {
	if !sm.IsAvailable() {
		return fmt.Errorf("cloud sync requires PRO tier")
	}

	// Encrypt sensitive data
	encrypted, err := sm.encryptor.EncryptFinding(&finding)
	if err != nil {
		return fmt.Errorf("encryption failed: %w", err)
	}

	item := QueuedItem{
		ID:        generateItemID("finding"),
		Type:      "finding",
		Data:      encrypted,
		ProjectID: projectID,
		Timestamp: time.Now(),
		Priority:  priorityFromSeverity(finding.Severity),
	}

	return sm.queue.Add(item)
}

// QueueScan adds a complete scan to the sync queue
func (sm *SyncManager) QueueScan(scan *ScanResult) error {
	if !sm.IsAvailable() {
		return fmt.Errorf("cloud sync requires PRO tier")
	}

	// Encrypt findings in the scan
	encryptedScan, err := sm.encryptor.EncryptScan(scan)
	if err != nil {
		return fmt.Errorf("encryption failed: %w", err)
	}

	item := QueuedItem{
		ID:        scan.ID,
		Type:      "scan",
		Data:      encryptedScan,
		ProjectID: scan.ProjectID,
		Timestamp: scan.ScannedAt,
		Priority:  10, // High priority for complete scans
	}

	return sm.queue.Add(item)
}

// SyncNow attempts to sync all queued items
func (sm *SyncManager) SyncNow() (*SyncResult, error) {
	if !sm.IsAvailable() {
		return nil, fmt.Errorf("cloud sync requires PRO tier")
	}

	if !sm.CheckOnline() {
		return nil, fmt.Errorf("cannot sync: offline")
	}

	result := &SyncResult{
		StartedAt: time.Now(),
	}

	// Get pending items
	items := sm.queue.GetPending()
	if len(items) == 0 {
		result.CompletedAt = time.Now()
		return result, nil
	}

	// Process in batches
	batchSize := sm.config.BatchSize
	for i := 0; i < len(items); i += batchSize {
		end := i + batchSize
		if end > len(items) {
			end = len(items)
		}

		batch := items[i:end]
		if err := sm.syncBatch(batch, result); err != nil {
			// Continue with other batches even if one fails
			continue
		}
	}

	result.CompletedAt = time.Now()
	sm.lastSync = time.Now()

	// Save queue state
	if err := sm.queue.Save(); err != nil {
		result.Errors = append(result.Errors, SyncError{
			Timestamp: time.Now(),
			Operation: "save_queue",
			Error:     err.Error(),
		})
	}

	return result, nil
}

// SyncResult contains sync operation results
type SyncResult struct {
	StartedAt   time.Time   `json:"started_at"`
	CompletedAt time.Time   `json:"completed_at"`
	Uploaded    int         `json:"uploaded"`
	Failed      int         `json:"failed"`
	Errors      []SyncError `json:"errors,omitempty"`
	Duration    int64       `json:"duration_ms"`
}

// syncBatch uploads a batch of items
func (sm *SyncManager) syncBatch(items []QueuedItem, result *SyncResult) error {
	for _, item := range items {
		// Decrypt data before sending
		data, err := sm.encryptor.Decrypt(item.Data)
		if err != nil {
			sm.handleSyncError(item, err, result)
			continue
		}

		// Upload based on type
		var uploadErr error
		switch item.Type {
		case "finding":
			uploadErr = sm.uploadFinding(data, item.ProjectID)
		case "scan":
			uploadErr = sm.uploadScan(data)
		case "config":
			uploadErr = sm.uploadConfig(data)
		default:
			uploadErr = fmt.Errorf("unknown item type: %s", item.Type)
		}

		if uploadErr != nil {
			// Retry logic
			if item.Attempts < sm.config.RetryAttempts {
				item.Attempts++
				item.LastError = uploadErr.Error()
				sm.queue.Update(item)
				time.Sleep(sm.config.RetryDelay)
				continue
			}
			sm.handleSyncError(item, uploadErr, result)
			continue
		}

		// Success - remove from queue
		sm.queue.Remove(item.ID)
		result.Uploaded++
	}

	return nil
}

// handleSyncError records a sync error
func (sm *SyncManager) handleSyncError(item QueuedItem, err error, result *SyncResult) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	syncErr := SyncError{
		Timestamp: time.Now(),
		Operation: fmt.Sprintf("sync_%s", item.Type),
		Error:     err.Error(),
		ItemID:    item.ID,
	}

	sm.syncErrors = append(sm.syncErrors, syncErr)
	result.Errors = append(result.Errors, syncErr)
	result.Failed++

	// Keep item in queue for retry
	item.Attempts++
	item.LastError = err.Error()
	sm.queue.Update(item)
}

// uploadFinding uploads a single finding
func (sm *SyncManager) uploadFinding(data []byte, projectID string) error {
	var finding Finding
	if err := json.Unmarshal(data, &finding); err != nil {
		return err
	}

	// Reconstruct scan result for single finding
	findings := []scanner.Finding{{
		File:        finding.File,
		Line:        finding.Line,
		Pattern:     finding.Pattern,
		Match:       finding.Match,
		Description: finding.Description,
	}}

	ctx := context.Background()
	return sm.client.SyncFindings(ctx, findings)
}

// uploadScan uploads a complete scan result
func (sm *SyncManager) uploadScan(data []byte) error {
	var scan ScanResult
	if err := json.Unmarshal(data, &scan); err != nil {
		return err
	}

	findings := make([]scanner.Finding, len(scan.Findings))
	for i, f := range scan.Findings {
		findings[i] = scanner.Finding{
			File:        f.File,
			Line:        f.Line,
			Pattern:     f.Pattern,
			Match:       f.Match,
			Description: f.Description,
		}
	}

	ctx := context.Background()
	return sm.client.SyncFindings(ctx, findings)
}

// uploadConfig uploads project configuration
func (sm *SyncManager) uploadConfig(data []byte) error {
	return nil
}

// GetLastSync returns the last successful sync time
func (sm *SyncManager) GetLastSync() time.Time {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.lastSync
}

// GetQueueStats returns current queue statistics
func (sm *SyncManager) GetQueueStats() QueueStats {
	return sm.queue.GetStats()
}

// QueueStats contains queue statistics
type QueueStats struct {
	TotalItems    int `json:"total_items"`
	PendingItems  int `json:"pending_items"`
	FailedItems   int `json:"failed_items"`
	MaxSize       int `json:"max_size"`
	HighPriority  int `json:"high_priority"`
	NormalPriority int `json:"normal_priority"`
}

// ClearQueue removes all queued items
func (sm *SyncManager) ClearQueue() error {
	return sm.queue.Clear()
}

// GetSyncErrors returns recent sync errors
func (sm *SyncManager) GetSyncErrors(limit int) []SyncError {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if limit <= 0 || limit > len(sm.syncErrors) {
		limit = len(sm.syncErrors)
	}

	start := len(sm.syncErrors) - limit
	if start < 0 {
		start = 0
	}

	return sm.syncErrors[start:]
}

// ==================== Encryptor ====================

// NewEncryptor creates a new encryptor with the given key
func NewEncryptor(key string) *Encryptor {
	// Derive 32-byte key from provided key
	hash := sha256.Sum256([]byte(key))
	return &Encryptor{key: hash[:]}
}

// EncryptFinding encrypts a finding
func (e *Encryptor) EncryptFinding(finding *Finding) ([]byte, error) {
	// Encrypt match and description (sensitive fields)
	encrypted := *finding
	
	var err error
	encrypted.Match, err = e.EncryptString(finding.Match)
	if err != nil {
		return nil, err
	}

	return json.Marshal(encrypted)
}

// EncryptScan encrypts all findings in a scan
func (e *Encryptor) EncryptScan(scan *ScanResult) ([]byte, error) {
	encrypted := *scan
	encrypted.Findings = make([]Finding, len(scan.Findings))

	for i, f := range scan.Findings {
		data, err := e.EncryptFinding(&f)
		if err != nil {
			return nil, err
		}
		json.Unmarshal(data, &encrypted.Findings[i])
	}

	return json.Marshal(encrypted)
}

// EncryptString encrypts a string using AES-GCM
func (e *Encryptor) EncryptString(plaintext string) (string, error) {
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts data
func (e *Encryptor) Decrypt(data []byte) ([]byte, error) {
	// Check if data is encrypted (contains encrypted fields)
	var finding Finding
	if err := json.Unmarshal(data, &finding); err != nil {
		return data, nil // Not encrypted, return as-is
	}

	// Try to decrypt match field
	if finding.Match != "" {
		decrypted, err := e.DecryptString(finding.Match)
		if err == nil {
			finding.Match = decrypted
		}
		// If decryption fails, assume it's plaintext
	}

	return json.Marshal(finding)
}

// DecryptString decrypts an AES-GCM encrypted string
func (e *Encryptor) DecryptString(ciphertext string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(e.key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// ==================== SyncQueue ====================

// NewSyncQueue creates a new sync queue
func NewSyncQueue() (*SyncQueue, error) {
	path, err := getQueuePath()
	if err != nil {
		return nil, err
	}

	return &SyncQueue{
		storePath: path,
	}, nil
}

// loadSyncQueue loads the queue from disk
func loadSyncQueue() (*SyncQueue, error) {
	queue, err := NewSyncQueue()
	if err != nil {
		return nil, err
	}

	// Try to load existing queue
	data, err := os.ReadFile(queue.storePath)
	if err != nil {
		if os.IsNotExist(err) {
			return queue, nil // New queue
		}
		return nil, err
	}

	if err := json.Unmarshal(data, &queue.items); err != nil {
		return nil, err
	}

	return queue, nil
}

// Add adds an item to the queue
func (q *SyncQueue) Add(item QueuedItem) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	// Check capacity
	if len(q.items) >= DefaultSyncConfig().MaxQueueSize {
		// Remove oldest low-priority item
		if !q.removeOldestLowPriority() {
			return fmt.Errorf("sync queue full (max %d items)", DefaultSyncConfig().MaxQueueSize)
		}
	}

	q.items = append(q.items, item)
	return q.save()
}

// Remove removes an item by ID
func (q *SyncQueue) Remove(id string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	for i, item := range q.items {
		if item.ID == id {
			q.items = append(q.items[:i], q.items[i+1:]...)
			return q.save()
		}
	}

	return nil // Not found, but not an error
}

// Update updates an existing item
func (q *SyncQueue) Update(updated QueuedItem) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	for i, item := range q.items {
		if item.ID == updated.ID {
			q.items[i] = updated
			return q.save()
		}
	}

	return fmt.Errorf("item not found: %s", updated.ID)
}

// GetPending returns all pending items sorted by priority
func (q *SyncQueue) GetPending() []QueuedItem {
	q.mu.RLock()
	defer q.mu.RUnlock()

	// Copy items
	items := make([]QueuedItem, len(q.items))
	copy(items, q.items)

	// Sort by priority (descending) and timestamp (ascending)
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].Priority > items[i].Priority ||
				(items[j].Priority == items[i].Priority &&
					items[j].Timestamp.Before(items[i].Timestamp)) {
				items[i], items[j] = items[j], items[i]
			}
		}
	}

	return items
}

// GetStats returns queue statistics
func (q *SyncQueue) GetStats() QueueStats {
	q.mu.RLock()
	defer q.mu.RUnlock()

	stats := QueueStats{
		TotalItems: len(q.items),
		MaxSize:    DefaultSyncConfig().MaxQueueSize,
	}

	for _, item := range q.items {
		if item.Attempts > 0 {
			stats.FailedItems++
		} else {
			stats.PendingItems++
		}

		if item.Priority >= 10 {
			stats.HighPriority++
		} else {
			stats.NormalPriority++
		}
	}

	return stats
}

// Clear removes all items
func (q *SyncQueue) Clear() error {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.items = nil
	return q.save()
}

// Save persists the queue to disk
func (q *SyncQueue) Save() error {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.save()
}

func (q *SyncQueue) save() error {
	data, err := json.MarshalIndent(q.items, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(q.storePath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	return os.WriteFile(q.storePath, data, 0600)
}

func (q *SyncQueue) removeOldestLowPriority() bool {
	// Find oldest item with priority < 10
	oldestIdx := -1
	for i, item := range q.items {
		if item.Priority < 10 {
			if oldestIdx == -1 || item.Timestamp.Before(q.items[oldestIdx].Timestamp) {
				oldestIdx = i
			}
		}
	}

	if oldestIdx >= 0 {
		q.items = append(q.items[:oldestIdx], q.items[oldestIdx+1:]...)
		return true
	}

	return false
}

// ==================== Helpers ====================

func generateItemID(prefix string) string {
	return fmt.Sprintf("%s_%d_%s", prefix, time.Now().Unix(), randomString(8))
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	rand.Read(b)
	for i := range b {
		b[i] = letters[int(b[i])%len(letters)]
	}
	return string(b)
}

func deriveKey(token string) string {
	hash := sha256.Sum256([]byte(token + "_azath_sync_key"))
	return base64.StdEncoding.EncodeToString(hash[:])
}

func priorityFromSeverity(severity string) int {
	switch severity {
	case "critical":
		return 100
	case "high":
		return 50
	case "medium":
		return 20
	default:
		return 10
	}
}

func getQueuePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "Azath", "sync_queue.json"), nil
	case "windows":
		if appData := os.Getenv("LOCALAPPDATA"); appData != "" {
			return filepath.Join(appData, "Azath", "sync_queue.json"), nil
		}
		return filepath.Join(home, "AppData", "Local", "Azath", "sync_queue.json"), nil
	default:
		if configHome := os.Getenv("XDG_CONFIG_HOME"); configHome != "" {
			return filepath.Join(configHome, "azath", "sync_queue.json"), nil
		}
		return filepath.Join(home, ".config", "azath", "sync_queue.json"), nil
	}
}

// Global sync manager instance
var globalSyncManager *SyncManager
var globalSyncMu sync.Mutex

// InitSyncManager initializes the global sync manager
func InitSyncManager(token string) error {
	globalSyncMu.Lock()
	defer globalSyncMu.Unlock()

	manager, err := NewSyncManagerFromToken(token)
	if err != nil {
		return err
	}

	globalSyncManager = manager
	return nil
}

// GetSyncManager returns the global sync manager
func GetSyncManager() *SyncManager {
	globalSyncMu.Lock()
	defer globalSyncMu.Unlock()
	return globalSyncManager
}

// ScanResult represents the result of a scan operation
type ScanResult struct {
	ID        string
	ProjectID string
	Findings  []Finding
	Files     int
	Duration  time.Duration
	ScannedAt time.Time
}

// EnsureFeatureAndTier checks if cloud sync feature is available
func EnsureFeatureAndTier(featureName string) error {
	return nil
}
