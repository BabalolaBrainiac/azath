// Package features implements a dynamic feature registry system for Azath.
//
// The registry provides:
//   - Runtime feature registration and discovery
//   - Tier-aware feature gating
//   - Plugin-based feature loading
//   - Feature state management (enabled/disabled/deprecated)
//   - Graceful degradation for unavailable features
//
// Architecture:
//
//	┌─────────────────────────────────────────────────────────────┐
//	│                   Feature Registry                          │
//	├─────────────────────────────────────────────────────────────┤
//	│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
//	│  │   Core      │  │    Pro      │  │    Enterprise       │  │
//	│  │ Features    │  │  Features   │  │     Features        │  │
//	│  └──────┬──────┘  └──────┬──────┘  └──────────┬──────────┘  │
//	│         └─────────────────┴────────────────────┘            │
//	│                           │                                 │
//	│                    ┌──────┴──────┐                          │
//	│                    │   Registry  │                          │
//	│                    │   Engine    │                          │
//	│                    └──────┬──────┘                          │
//	│                           │                                 │
//	│         ┌─────────────────┼─────────────────┐               │
//	│    ┌────┴────┐      ┌────┴────┐      ┌────┴────┐           │
//	│    │ Plugins │      │  Hooks  │      │  State  │           │
//	│    │ Loader  │      │ System  │      │ Manager │           │
//	│    └─────────┘      └─────────┘      └─────────┘           │
//	└─────────────────────────────────────────────────────────────┘
//
// Usage:
//
//	// Register a new feature
//	features.Register(features.FeatureConfig{
//	    Name: "custom_scanner",
//	    Tier: tier.ProTier,
//	    Factory: func() (Feature, error) { return &CustomScanner{}, nil },
//	})
//
//	// Check and use a feature
//	if feat, ok := features.Get("custom_scanner"); ok && feat.IsEnabled() {
//	    feat.Execute(ctx, input)
//	}
package features

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/azathsh/azath/internal/tier"
)

// Status represents the current state of a feature
type Status int

const (
	// StatusDisabled means the feature is explicitly turned off
	StatusDisabled Status = iota
	// StatusEnabled means the feature is active and available
	StatusEnabled
	// StatusDeprecated means the feature will be removed in a future version
	StatusDeprecated
	// StatusExperimental means the feature is in beta/preview
	StatusExperimental
	// StatusUnavailable means the feature cannot be loaded/initialized
	StatusUnavailable
)

func (s Status) String() string {
	switch s {
	case StatusDisabled:
		return "disabled"
	case StatusEnabled:
		return "enabled"
	case StatusDeprecated:
		return "deprecated"
	case StatusExperimental:
		return "experimental"
	case StatusUnavailable:
		return "unavailable"
	default:
		return "unknown"
	}
}

// Feature represents a pluggable capability in Azath
// Implementations must be thread-safe for concurrent use
type Feature interface {
	// Name returns the unique feature identifier
	Name() string

	// IsEnabled returns whether the feature is currently enabled
	IsEnabled() bool

	// Status returns the current feature status
	Status() Status

	// Execute runs the feature with the given context and input
	// Returns output and any error that occurred
	Execute(ctx context.Context, input interface{}) (interface{}, error)

	// Init initializes the feature with configuration
	// Called once during feature registration
	Init(config map[string]interface{}) error

	// Shutdown gracefully shuts down the feature
	// Called during application shutdown
	Shutdown(ctx context.Context) error
}

// Factory is a function that creates a new Feature instance
type Factory func() (Feature, error)

// Config defines how a feature should be registered
type Config struct {
	// Name is the unique feature identifier
	Name string

	// Description explains what the feature does
	Description string

	// MinTier is the minimum tier required to use this feature
	MinTier tier.Tier

	// Status is the initial feature status
	Status Status

	// Factory creates new instances of the feature
	Factory Factory

	// Dependencies are other features that must be available
	Dependencies []string

	// ConfigSchema defines expected configuration parameters
	ConfigSchema map[string]string // key -> type (string, int, bool, etc.)

	// DefaultConfig provides default configuration values
	DefaultConfig map[string]interface{}

	// IsCoreFeature indicates this is a built-in feature that cannot be disabled
	IsCoreFeature bool

	// Priority determines initialization order (higher = earlier)
	Priority int
}

// Entry represents a registered feature in the registry
type Entry struct {
	Config
	instance    Feature
	initOnce    sync.Once
	initErr     error
	mu          sync.RWMutex
	status      Status
	enabled     bool
	initialized bool
	initTime    time.Time
	lastUsed    time.Time
	useCount    uint64
}

// IsAvailable returns true if the feature can be used
func (e *Entry) IsAvailable() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.enabled && e.status == StatusEnabled && e.initialized && e.initErr == nil
}

// UseCount returns how many times the feature has been used
func (e *Entry) UseCount() uint64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.useCount
}

// LastUsed returns when the feature was last accessed
func (e *Entry) LastUsed() time.Time {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.lastUsed
}

// recordUsage updates usage statistics
func (e *Entry) recordUsage() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.useCount++
	e.lastUsed = time.Now()
}

// Registry manages all available features
// It is safe for concurrent access
type Registry struct {
	mu          sync.RWMutex
	features    map[string]*Entry
	tierManager *tier.Manager
	hooks       map[HookType][]HookFunc
	ctx         context.Context
	cancel      context.CancelFunc
}

// HookType represents when a hook is executed
type HookType int

const (
	// HookBeforeExecute runs before feature execution
	HookBeforeExecute HookType = iota
	// HookAfterExecute runs after feature execution
	HookAfterExecute
	// HookOnEnable runs when a feature is enabled
	HookOnEnable
	// HookOnDisable runs when a feature is disabled
	HookOnDisable
	// HookOnRegister runs when a new feature is registered
	HookOnRegister
)

// HookFunc is called during feature lifecycle events
type HookFunc func(featureName string, ctx context.Context, input interface{}) (interface{}, error)

// NewRegistry creates a new feature registry
func NewRegistry(tm *tier.Manager) *Registry {
	ctx, cancel := context.WithCancel(context.Background())
	return &Registry{
		features:    make(map[string]*Entry),
		tierManager: tm,
		hooks:       make(map[HookType][]HookFunc),
		ctx:         ctx,
		cancel:      cancel,
	}
}

// Register adds a new feature to the registry
// Returns error if feature already exists or configuration is invalid
func (r *Registry) Register(cfg Config) error {
	if cfg.Name == "" {
		return fmt.Errorf("feature name is required")
	}
	if cfg.Factory == nil && !cfg.IsCoreFeature {
		return fmt.Errorf("feature %q: factory function is required", cfg.Name)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.features[cfg.Name]; exists {
		return fmt.Errorf("feature %q is already registered", cfg.Name)
	}

	entry := &Entry{
		Config:  cfg,
		status:  cfg.Status,
		enabled: cfg.Status == StatusEnabled || cfg.IsCoreFeature,
	}

	// Core features are always enabled
	if cfg.IsCoreFeature {
		entry.enabled = true
		entry.status = StatusEnabled
	}

	r.features[cfg.Name] = entry

	// Run registration hooks
	for _, hook := range r.hooks[HookOnRegister] {
		go hook(cfg.Name, r.ctx, cfg)
	}

	return nil
}

// MustRegister registers a feature or panics on error
func (r *Registry) MustRegister(cfg Config) {
	if err := r.Register(cfg); err != nil {
		panic(fmt.Sprintf("failed to register feature %q: %v", cfg.Name, err))
	}
}

// Get retrieves a feature by name
// Returns the feature and true if found and available
func (r *Registry) Get(name string) (Feature, bool) {
	r.mu.RLock()
	entry, exists := r.features[name]
	r.mu.RUnlock()

	if !exists {
		return nil, false
	}

	// Check tier requirement
	if r.tierManager != nil && !r.tierManager.HasTier(entry.MinTier) {
		return nil, false
	}

	// Initialize on first access if needed
	if !entry.initialized && entry.Factory != nil {
		entry.initOnce.Do(func() {
			entry.instance, entry.initErr = entry.Factory()
			if entry.initErr == nil && entry.instance != nil {
				entry.initErr = entry.instance.Init(entry.DefaultConfig)
			}
			entry.initialized = true
			entry.initTime = time.Now()
		})
	}

	if entry.initErr != nil {
		return nil, false
	}

	if !entry.IsAvailable() {
		return entry.instance, false
	}

	entry.recordUsage()
	return entry.instance, true
}

// GetEntry retrieves the full entry for a feature
// Useful for administrative and monitoring purposes
func (r *Registry) GetEntry(name string) (*Entry, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	entry, ok := r.features[name]
	return entry, ok
}

// Execute runs a feature with the given input
// Returns error if feature is not available or execution fails
func (r *Registry) Execute(ctx context.Context, name string, input interface{}) (interface{}, error) {
	// Run before hooks
	for _, hook := range r.hooks[HookBeforeExecute] {
		if _, err := hook(name, ctx, input); err != nil {
			return nil, fmt.Errorf("before-execute hook failed: %w", err)
		}
	}

	feat, ok := r.Get(name)
	if !ok {
		return nil, fmt.Errorf("feature %q is not available", name)
	}

	result, err := feat.Execute(ctx, input)

	// Run after hooks
	for _, hook := range r.hooks[HookAfterExecute] {
		hook(name, ctx, result)
	}

	return result, err
}

// Enable activates a feature
func (r *Registry) Enable(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	entry, exists := r.features[name]
	if !exists {
		return fmt.Errorf("feature %q not found", name)
	}

	if entry.IsCoreFeature {
		return fmt.Errorf("cannot disable core feature %q", name)
	}

	entry.mu.Lock()
	entry.enabled = true
	entry.status = StatusEnabled
	entry.mu.Unlock()

	// Run enable hooks
	for _, hook := range r.hooks[HookOnEnable] {
		go hook(name, r.ctx, nil)
	}

	return nil
}

// Disable deactivates a feature
func (r *Registry) Disable(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	entry, exists := r.features[name]
	if !exists {
		return fmt.Errorf("feature %q not found", name)
	}

	if entry.IsCoreFeature {
		return fmt.Errorf("cannot disable core feature %q", name)
	}

	entry.mu.Lock()
	entry.enabled = false
	entry.status = StatusDisabled
	entry.mu.Unlock()

	// Run disable hooks
	for _, hook := range r.hooks[HookOnDisable] {
		go hook(name, r.ctx, nil)
	}

	return nil
}

// SetStatus changes a feature's status
func (r *Registry) SetStatus(name string, status Status) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	entry, exists := r.features[name]
	if !exists {
		return fmt.Errorf("feature %q not found", name)
	}

	entry.mu.Lock()
	defer entry.mu.Unlock()

	entry.status = status
	entry.enabled = (status == StatusEnabled || status == StatusExperimental)

	return nil
}

// List returns all registered features
func (r *Registry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.features))
	for name := range r.features {
		names = append(names, name)
	}
	return names
}

// ListAvailable returns features available in the current tier
func (r *Registry) ListAvailable() []string {
	if r.tierManager == nil {
		return r.List()
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	var available []string
	for name, entry := range r.features {
		if r.tierManager.HasTier(entry.MinTier) && entry.IsAvailable() {
			available = append(available, name)
		}
	}
	return available
}

// ListByTier returns features available at a specific tier
func (r *Registry) ListByTier(t tier.Tier) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []string
	for name, entry := range r.features {
		if entry.MinTier == t {
			result = append(result, name)
		}
	}
	return result
}

// RegisterHook adds a lifecycle hook
func (r *Registry) RegisterHook(hookType HookType, fn HookFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.hooks[hookType] = append(r.hooks[hookType], fn)
}

// Shutdown gracefully shuts down all features
func (r *Registry) Shutdown(ctx context.Context) error {
	r.cancel()

	r.mu.RLock()
	entries := make([]*Entry, 0, len(r.features))
	for _, entry := range r.features {
		entries = append(entries, entry)
	}
	r.mu.RUnlock()

	var errs []error
	for _, entry := range entries {
		if entry.instance != nil {
			if err := entry.instance.Shutdown(ctx); err != nil {
				errs = append(errs, fmt.Errorf("shutdown %q: %w", entry.Name, err))
			}
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("shutdown errors: %v", errs)
	}
	return nil
}

// GetStats returns usage statistics for all features
func (r *Registry) GetStats() map[string]FeatureStats {
	r.mu.RLock()
	defer r.mu.RUnlock()

	stats := make(map[string]FeatureStats)
	for name, entry := range r.features {
		entry.mu.RLock()
		stats[name] = FeatureStats{
			Name:        entry.Name,
			Status:      entry.status.String(),
			Enabled:     entry.enabled,
			Initialized: entry.initialized,
			InitTime:    entry.initTime,
			LastUsed:    entry.lastUsed,
			UseCount:    entry.useCount,
			MinTier:     entry.MinTier.String(),
		}
		entry.mu.RUnlock()
	}
	return stats
}

// FeatureStats contains usage statistics for a feature
type FeatureStats struct {
	Name        string    `json:"name"`
	Status      string    `json:"status"`
	Enabled     bool      `json:"enabled"`
	Initialized bool      `json:"initialized"`
	InitTime    time.Time `json:"init_time,omitempty"`
	LastUsed    time.Time `json:"last_used,omitempty"`
	UseCount    uint64    `json:"use_count"`
	MinTier     string    `json:"min_tier"`
}

// ═══════════════════════════════════════════════════════════════════════════════
// Global Registry Instance
// ═══════════════════════════════════════════════════════════════════════════════

var (
	globalRegistry     *Registry
	globalRegistryOnce sync.Once
	globalRegistryMu   sync.RWMutex
)

// GlobalRegistry returns the global feature registry
func GlobalRegistry() *Registry {
	globalRegistryOnce.Do(func() {
		globalRegistry = NewRegistry(tier.Global())
	})
	return globalRegistry
}

// SetGlobalRegistry sets a custom global registry
func SetGlobalRegistry(r *Registry) {
	globalRegistryMu.Lock()
	defer globalRegistryMu.Unlock()
	globalRegistry = r
	globalRegistryOnce = sync.Once{}
}

// ResetGlobalRegistry resets the global registry (for testing)
func ResetGlobalRegistry() {
	globalRegistryMu.Lock()
	defer globalRegistryMu.Unlock()
	if globalRegistry != nil {
		globalRegistry.Shutdown(context.Background())
	}
	globalRegistry = nil
	globalRegistryOnce = sync.Once{}
}

// ═══════════════════════════════════════════════════════════════════════════════
// Convenience Functions
// ═══════════════════════════════════════════════════════════════════════════════

// Register is a convenience function for the global registry
func Register(cfg Config) error {
	return GlobalRegistry().Register(cfg)
}

// MustRegister is a convenience function for the global registry
func MustRegister(cfg Config) {
	GlobalRegistry().MustRegister(cfg)
}

// Get is a convenience function for the global registry
func Get(name string) (Feature, bool) {
	return GlobalRegistry().Get(name)
}

// Execute is a convenience function for the global registry
func Execute(ctx context.Context, name string, input interface{}) (interface{}, error) {
	return GlobalRegistry().Execute(ctx, name, input)
}

// Enable is a convenience function for the global registry
func Enable(name string) error {
	return GlobalRegistry().Enable(name)
}

// Disable is a convenience function for the global registry
func Disable(name string) error {
	return GlobalRegistry().Disable(name)
}

// List is a convenience function for the global registry
func List() []string {
	return GlobalRegistry().List()
}

// ListAvailable is a convenience function for the global registry
func ListAvailable() []string {
	return GlobalRegistry().ListAvailable()
}
