// Package scanner/engine provides the high-performance scanning engine for Azath.
//
// The engine is designed for scale:
//   - Worker pool pattern for concurrent scanning
//   - Streaming results to minimize memory usage
//   - Early termination for performance
//   - Plugin-based pattern loading
//   - Progress callbacks for long-running scans
//   - Cancellation support via context
//
// Example usage:
//
//	engine := scanner.NewEngine(scanner.EngineConfig{
//	    Concurrency: 10,
//	    MaxFileSize: 10 * 1024 * 1024,
//	})
//
//	results, err := engine.ScanDirectory(ctx, "/path/to/scan", scanner.ScanOptions{
//	    IncludeHidden: false,
//	    OnFinding: func(f scanner.Finding) {
//	        // Handle finding immediately
//	    },
//	})
package scanner

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// EngineConfig configures the scanning engine
type EngineConfig struct {
	// Concurrency is the number of parallel workers
	Concurrency int

	// MaxFileSize is the maximum file size to scan (bytes)
	MaxFileSize int64

	// BufferSize is the line buffer size for scanning
	BufferSize int

	// EnableProfiling enables performance profiling
	EnableProfiling bool
}

// DefaultEngineConfig returns sensible defaults
func DefaultEngineConfig() EngineConfig {
	return EngineConfig{
		Concurrency:     10,
		MaxFileSize:     10 * 1024 * 1024, // 10MB
		BufferSize:      64 * 1024,        // 64KB
		EnableProfiling: false,
	}
}

// ScanOptions configures a specific scan operation
type ScanOptions struct {
	// MaxDepth limits directory traversal depth (-1 for unlimited)
	MaxDepth int

	// IncludeHidden includes hidden files and directories
	IncludeHidden bool

	// FollowSymlinks follows symbolic links
	FollowSymlinks bool

	// ExcludePatterns are glob patterns for paths to skip
	ExcludePatterns []string

	// IncludePatterns are glob patterns for paths to include (empty = all)
	IncludePatterns []string

	// ExcludeDirs are directory names to skip
	ExcludeDirs []string

	// SeverityFilter only returns findings of this severity or higher
	SeverityFilter string

	// OnFinding is called for each finding (for streaming results)
	OnFinding func(Finding)

	// OnProgress is called periodically with scan progress
	OnProgress func(ScanProgress)

	// ProgressInterval controls how often OnProgress is called
	ProgressInterval time.Duration
}

// DefaultScanOptions returns sensible defaults
func DefaultScanOptions() ScanOptions {
	return ScanOptions{
		MaxDepth:         -1,
		IncludeHidden:    false,
		FollowSymlinks:   false,
		ExcludePatterns:  []string{},
		IncludePatterns:  []string{},
		ExcludeDirs:      defaultExcludeDirs(),
		SeverityFilter:   "",
		ProgressInterval: 5 * time.Second,
	}
}

func defaultExcludeDirs() []string {
	return []string{
		".git", ".svn", ".hg",
		"node_modules", "vendor", ".venv", "venv", "env",
		"__pycache__", ".cache", ".npm", ".yarn", ".pnpm",
		"dist", "build", "out", ".next", ".nuxt", ".output",
		"coverage", ".nyc_output", ".parcel-cache", ".turbo",
		".terraform", ".pulumi", ".wrangler", ".vercel", ".netlify",
		".idea", ".vscode", ".vs", ".cursor",
		"target", "bin", "obj", ".gradle", "pkg", "_build",
	}
}

// ScanProgress reports scan progress
type ScanProgress struct {
	FilesScanned   int64
	FilesWithIssues int64
	TotalFindings  int64
	CurrentPath    string
	ElapsedTime    time.Duration
}

// ScanResult contains the complete scan results
type ScanResult struct {
	Findings     []Finding
	Stats        ScanStats
	Duration     time.Duration
	FilesScanned int64
	Errors       []error
}

// Engine is the high-performance scanning engine
type Engine struct {
	config    EngineConfig
	registry  *PatternRegistry
	patterns  []PluginPattern // Cached patterns
	patternsMu sync.RWMutex
}

// NewEngine creates a new scanning engine
func NewEngine(config EngineConfig) *Engine {
	return &Engine{
		config:   config,
		registry: GlobalPatternRegistry(),
	}
}

// SetRegistry sets a custom pattern registry
func (e *Engine) SetRegistry(registry *PatternRegistry) {
	e.registry = registry
	e.refreshPatterns()
}

// refreshPatterns updates the cached pattern list
func (e *Engine) refreshPatterns() {
	e.patternsMu.Lock()
	defer e.patternsMu.Unlock()
	e.patterns = e.registry.GetAllPatterns()
}

// ScanDirectory scans a directory for secrets
func (e *Engine) ScanDirectory(ctx context.Context, rootPath string, opts ScanOptions) (*ScanResult, error) {
	startTime := time.Now()

	// Ensure patterns are loaded
	e.patternsMu.RLock()
	if len(e.patterns) == 0 {
		e.patternsMu.RUnlock()
		e.refreshPatterns()
	} else {
		e.patternsMu.RUnlock()
	}

	result := &ScanResult{
		Findings: make([]Finding, 0),
		Errors:   make([]error, 0),
	}

	// Channel for files to scan
	fileChan := make(chan string, e.config.Concurrency*2)

	// Channel for findings
	findingChan := make(chan Finding, 100)

	// Channel for errors
	errorChan := make(chan error, 10)

	// Progress tracking
	var filesScanned atomic.Int64
	var filesWithIssues atomic.Int64
	var totalFindings atomic.Int64

	// Context for cancellation
	scanCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < e.config.Concurrency; i++ {
		wg.Add(1)
		go e.worker(scanCtx, &wg, fileChan, findingChan, errorChan, &filesScanned, &filesWithIssues, &totalFindings, opts)
	}

	// Start progress reporter
	progressDone := make(chan struct{})
	if opts.OnProgress != nil {
		go e.progressReporter(scanCtx, opts, &filesScanned, &filesWithIssues, progressDone)
	} else {
		close(progressDone)
	}

	// Start finding collector
	findingsDone := make(chan struct{})
	go func() {
		defer close(findingsDone)
		for finding := range findingChan {
			if opts.OnFinding != nil {
				opts.OnFinding(finding)
			}
			result.Findings = append(result.Findings, finding)
		}
	}()

	// Start error collector
	errorsDone := make(chan struct{})
	go func() {
		defer close(errorsDone)
		for err := range errorChan {
			result.Errors = append(result.Errors, err)
		}
	}()

	// Walk directory and enqueue files
	err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Continue on errors
		}

		// Check for cancellation
		select {
		case <-scanCtx.Done():
			return scanCtx.Err()
		default:
		}

		// Handle directories
		if info.IsDir() {
			return e.shouldEnterDir(path, info.Name(), rootPath, opts)
		}

		// Check if file should be scanned
		if !e.shouldScanFile(path, info, opts) {
			return nil
		}

		// Enqueue file
		select {
		case fileChan <- path:
		case <-scanCtx.Done():
			return scanCtx.Err()
		}

		return nil
	})

	// Close file channel and wait for workers
	close(fileChan)
	wg.Wait()

	// Close finding channel and wait for collector
	close(findingChan)
	<-findingsDone

	// Close error channel and wait for collector
	close(errorChan)
	<-errorsDone

	// Wait for progress reporter
	<-progressDone

	// Populate result
	result.Duration = time.Since(startTime)
	result.FilesScanned = filesScanned.Load()
	result.Stats = ScanStats{
		TotalFiles:      filesScanned.Load(),
		FilesWithIssues: filesWithIssues.Load(),
		SafeFiles:       filesScanned.Load() - filesWithIssues.Load(),
		TotalFindings:   totalFindings.Load(),
	}

	if err != nil && err != context.Canceled {
		return result, err
	}

	return result, nil
}

// ScanFile scans a single file
func (e *Engine) ScanFile(ctx context.Context, path string, opts ScanOptions) ([]Finding, error) {
	// Check file size
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	if info.Size() > e.config.MaxFileSize {
		return nil, fmt.Errorf("file exceeds maximum size: %d > %d", info.Size(), e.config.MaxFileSize)
	}

	// Ensure patterns are loaded
	e.patternsMu.RLock()
	patterns := e.patterns
	e.patternsMu.RUnlock()

	return e.scanFileContent(ctx, path, patterns, opts)
}

// shouldEnterDir determines if we should enter a directory
func (e *Engine) shouldEnterDir(path, name, root string, opts ScanOptions) error {
	// Check depth
	if opts.MaxDepth >= 0 {
		rel, err := filepath.Rel(root, path)
		if err == nil {
			depth := strings.Count(rel, string(filepath.Separator))
			if depth > opts.MaxDepth {
				return filepath.SkipDir
			}
		}
	}

	// Check hidden
	if !opts.IncludeHidden && strings.HasPrefix(name, ".") {
		// Allow specific hidden directories
		allowed := []string{".env", ".aws", ".docker", ".kube", ".cursor"}
		for _, a := range allowed {
			if name == a {
				return nil
			}
		}
		return filepath.SkipDir
	}

	// Check excluded directories
	for _, exclude := range opts.ExcludeDirs {
		if name == exclude || strings.HasPrefix(name, exclude+"-") || strings.HasPrefix(name, exclude+" ") {
			return filepath.SkipDir
		}
	}

	return nil
}

// shouldScanFile determines if a file should be scanned
func (e *Engine) shouldScanFile(path string, info os.FileInfo, opts ScanOptions) bool {
	// Check size
	if info.Size() > e.config.MaxFileSize {
		return false
	}

	name := filepath.Base(path)

	// Check hidden files
	if !opts.IncludeHidden && strings.HasPrefix(name, ".") {
		// Allow .env files
		if !strings.HasPrefix(name, ".env") {
			return false
		}
	}

	// Check include patterns
	if len(opts.IncludePatterns) > 0 {
		included := false
		for _, pattern := range opts.IncludePatterns {
			matched, _ := filepath.Match(pattern, name)
			if matched {
				included = true
				break
			}
		}
		if !included {
			return false
		}
	}

	// Check exclude patterns
	for _, pattern := range opts.ExcludePatterns {
		matched, _ := filepath.Match(pattern, name)
		if matched {
			return false
		}
	}

	// Use existing shouldSkip for binary/media files
	return !shouldSkip(path)
}

// worker processes files from the channel
func (e *Engine) worker(ctx context.Context, wg *sync.WaitGroup, files <-chan string, findings chan<- Finding, errors chan<- error, filesScanned, filesWithIssues, totalFindings *atomic.Int64, opts ScanOptions) {
	defer wg.Done()

	// Cache patterns locally for this worker
	e.patternsMu.RLock()
	patterns := e.patterns
	e.patternsMu.RUnlock()

	for path := range files {
		select {
		case <-ctx.Done():
			return
		default:
		}

		fileFindings, err := e.scanFileContent(ctx, path, patterns, opts)
		if err != nil {
			select {
			case errors <- err:
			case <-ctx.Done():
				return
			}
			continue
		}

		filesScanned.Add(1)

		if len(fileFindings) > 0 {
			filesWithIssues.Add(1)
			totalFindings.Add(int64(len(fileFindings)))

			for _, f := range fileFindings {
				select {
				case findings <- f:
				case <-ctx.Done():
					return
				}
			}
		}
	}
}

// scanFileContent scans a single file's content
func (e *Engine) scanFileContent(ctx context.Context, path string, patterns []PluginPattern, opts ScanOptions) ([]Finding, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return e.scanReader(ctx, path, file, patterns, opts)
}

// scanReader scans content from a reader
func (e *Engine) scanReader(ctx context.Context, path string, r io.Reader, patterns []PluginPattern, opts ScanOptions) ([]Finding, error) {
	var findings []Finding

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, e.config.BufferSize), e.config.BufferSize)

	lineNum := 0
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return findings, ctx.Err()
		default:
		}

		lineNum++
		line := scanner.Text()

		// Skip comments and false positives
		if isLikelyFalsePositive(line) {
			continue
		}

		// Skip environment variable references
		if isEnvVarReference(line) {
			continue
		}

		// Check patterns
		for _, pattern := range patterns {
			// Use prefilter if available
			if pattern.PreFilter != nil && !pattern.PreFilter(line) {
				continue
			}

			if pattern.Regex.MatchString(line) {
				match := pattern.Regex.FindString(line)

				// Check severity filter
				if opts.SeverityFilter != "" && severityRank(pattern.Severity) < severityRank(opts.SeverityFilter) {
					continue
				}

				findings = append(findings, Finding{
					File:        path,
					Line:        lineNum,
					Pattern:     pattern.Name,
					Match:       redact(match),
					Description: pattern.Description,
				})
			}
		}

		// Check entropy
		if finding := checkHighEntropy(path, lineNum, line); finding != nil {
			findings = append(findings, *finding)
		}
	}

	return findings, scanner.Err()
}

// progressReporter periodically reports progress
func (e *Engine) progressReporter(ctx context.Context, opts ScanOptions, filesScanned, filesWithIssues *atomic.Int64, done chan<- struct{}) {
	defer close(done)

	ticker := time.NewTicker(opts.ProgressInterval)
	defer ticker.Stop()

	startTime := time.Now()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			opts.OnProgress(ScanProgress{
				FilesScanned:    filesScanned.Load(),
				FilesWithIssues: filesWithIssues.Load(),
				ElapsedTime:     time.Since(startTime),
			})
		}
	}
}

// severityRank returns a numeric rank for severity comparison
func severityRank(severity string) int {
	switch severity {
	case "critical":
		return 4
	case "high":
		return 3
	case "medium":
		return 2
	case "low":
		return 1
	default:
		return 0
	}
}

// ScanStats holds statistics about a scan
type ScanStats struct {
	TotalFiles      int64
	FilesWithIssues int64
	SafeFiles       int64
	TotalFindings   int64
}

// Compatibility layer: maintain backward compatibility with existing code

// ScanFilesAdvanced is the legacy function, now using the new engine
func ScanFilesAdvanced(files []string) []Finding {
	engine := NewEngine(DefaultEngineConfig())
	var allFindings []Finding
	var mu sync.Mutex

	opts := DefaultScanOptions()
	opts.OnFinding = func(f Finding) {
		mu.Lock()
		allFindings = append(allFindings, f)
		mu.Unlock()
	}

	ctx := context.Background()

	for _, file := range files {
		findings, err := engine.ScanFile(ctx, file, opts)
		if err == nil {
			mu.Lock()
			allFindings = append(allFindings, findings...)
			mu.Unlock()
		}
	}

	return deduplicateFindings(allFindings)
}
