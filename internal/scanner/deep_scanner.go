package scanner

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
)

// DeepScanOptions configures deep scanning behavior
type DeepScanOptions struct {
	MaxDepth        int      // Maximum directory depth (-1 for unlimited)
	IncludeHidden   bool     // Include hidden files/directories
	FollowSymlinks  bool     // Follow symbolic links
	MaxFileSize     int64    // Maximum file size to scan (bytes)
	ExcludeDirs     []string // Directories to exclude
	IncludePatterns []string // File patterns to include (glob)
	ExcludePatterns []string // File patterns to exclude (glob)
	Concurrent      int      // Number of concurrent scanners
}

// DefaultDeepScanOptions returns sensible defaults
func DefaultDeepScanOptions() DeepScanOptions {
	return DeepScanOptions{
		MaxDepth:      -1, // Unlimited
		IncludeHidden: false,
		FollowSymlinks: false,
		MaxFileSize:   10 * 1024 * 1024, // 10MB
		ExcludeDirs: []string{
			// Version control
			".git", ".svn", ".hg",
			// Package managers
			"node_modules", "vendor", ".venv", "venv", "env",
			"__pycache__", ".cache", ".npm", ".yarn", ".pnpm",
			// Build outputs
			"dist", "build", "out", ".next", ".nuxt", ".output", ".open-next",
			"coverage", ".nyc_output", ".parcel-cache", ".turbo",
			// Infrastructure/tooling
			".terraform", ".pulumi", ".wrangler", ".vercel", ".netlify",
			// IDE/editor
			".idea", ".vscode", ".vs", ".cursor",
			// Language-specific build dirs
			"target", "bin", "obj", ".gradle", "pkg", "_build",
		},
		Concurrent: 10,
	}
}

// DeepScanner handles recursive directory scanning
type DeepScanner struct {
	options    DeepScanOptions
	findings   []Finding
	mu         sync.Mutex
	wg         sync.WaitGroup
	fileChan   chan string
	errorCount int
	stats      ScanStats
}

// NewDeepScanner creates a new deep scanner
func NewDeepScanner(options DeepScanOptions) *DeepScanner {
	if options.Concurrent <= 0 {
		options.Concurrent = 10
	}
	return &DeepScanner{
		options:  options,
		findings: make([]Finding, 0),
		fileChan: make(chan string, 1000),
	}
}

// GetStats returns the scan statistics
func (ds *DeepScanner) GetStats() ScanStats {
	return ds.stats
}

// ScanDirectory recursively scans a directory for secrets
func (ds *DeepScanner) ScanDirectory(rootPath string) ([]Finding, error) {
	// Start worker goroutines
	for i := 0; i < ds.options.Concurrent; i++ {
		ds.wg.Add(1)
		go ds.worker()
	}

	// Walk directory tree
	err := filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // Continue on errors
		}

		// Get relative path for depth calculation
		relPath, _ := filepath.Rel(rootPath, path)
		depth := strings.Count(relPath, string(filepath.Separator))

		// Check max depth
		if ds.options.MaxDepth >= 0 && depth > ds.options.MaxDepth {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Handle directories
		if d.IsDir() {
			name := d.Name()

			// Skip excluded directories (exact match or prefix match for variants)
			for _, exclude := range ds.options.ExcludeDirs {
				// Exact match
				if name == exclude {
					return filepath.SkipDir
				}
				// Prefix match for variants like ".next 2", "build-output", etc.
				if strings.HasPrefix(name, exclude+" ") || strings.HasPrefix(name, exclude+"-") {
					return filepath.SkipDir
				}
			}

			// For hidden directories: only skip if explicitly excluded above
			// Security scanners need to scan .cursor, .aws, .docker, etc.
			// The ExcludeDirs already contains .git, .vscode, etc.

			return nil
		}

		// Handle files
		name := d.Name()

		// For hidden files: scan them ALL by default
		// Security scanners need full coverage - secrets can hide anywhere
		// Only skip if IncludeHidden is false AND it's a non-sensitive hidden file AND not in a sensitive hidden dir
		if !ds.options.IncludeHidden && strings.HasPrefix(name, ".") {
			// Always scan files that commonly contain secrets
			sensitiveHiddenFiles := []string{".env", ".npmrc", ".pypirc", ".netrc", ".htpasswd", ".aws", ".docker", ".kube"}
			isSensitive := false
			for _, sf := range sensitiveHiddenFiles {
				if name == sf || strings.HasPrefix(name, ".env") {
					isSensitive = true
					break
				}
			}
			// Also scan hidden files inside hidden directories (like .cursor/rules/*.mdc)
			// since those were already allowed by directory traversal
			if !isSensitive {
				// Check if parent has dots (meaning we're in a hidden dir that wasn't excluded)
				// If we got here, the directory was allowed, so scan the file
				parentDir := filepath.Dir(path)
				if strings.Contains(parentDir, "/.") {
					isSensitive = true // File is in a hidden dir that was allowed
				}
			}
			if !isSensitive {
				return nil
			}
		}

		// Check file size
		if info, err := d.Info(); err == nil {
			if ds.options.MaxFileSize > 0 && info.Size() > ds.options.MaxFileSize {
				return nil
			}
		}

		// Skip files that shouldn't be scanned
		if shouldSkip(path) {
			return nil
		}

		// Check sensitive file patterns first
		for _, pattern := range SensitiveFilePatterns {
			matched, _ := filepath.Match(pattern.Pattern, name)
			if matched {
				ds.mu.Lock()
				ds.findings = append(ds.findings, Finding{
					File:        path,
					Line:        0,
					Pattern:     "Sensitive File",
					Match:       name,
					Description: pattern.Description,
				})
				ds.mu.Unlock()
			}
		}

		// Queue file for scanning
		ds.fileChan <- path

		return nil
	})

	// Close channel and wait for workers
	close(ds.fileChan)
	ds.wg.Wait()

	return ds.findings, err
}

// worker processes files from the channel
func (ds *DeepScanner) worker() {
	defer ds.wg.Done()

	for path := range ds.fileChan {
		atomic.AddInt64(&ds.stats.TotalFiles, 1)

		findings := ds.scanFileAdvanced(path)
		if len(findings) > 0 {
			atomic.AddInt64(&ds.stats.FilesWithIssues, 1)
			atomic.AddInt64(&ds.stats.TotalFindings, int64(len(findings)))
			ds.mu.Lock()
			ds.findings = append(ds.findings, findings...)
			ds.mu.Unlock()
		} else {
			atomic.AddInt64(&ds.stats.SafeFiles, 1)
		}
	}
}

// scanFileAdvanced applies both basic and advanced patterns
func (ds *DeepScanner) scanFileAdvanced(path string) []Finding {
	var findings []Finding

	file, err := os.Open(path)
	if err != nil {
		return findings
	}
	defer file.Close()

	// Read file content
	content, err := os.ReadFile(path)
	if err != nil {
		return findings
	}

	lines := strings.Split(string(content), "\n")

	for lineNum, line := range lines {
		// Skip comments and likely false positives
		if isLikelyFalsePositive(line) {
			continue
		}

		// Check basic patterns (from original patterns.go)
		for _, pattern := range DefaultPatterns {
			if pattern.Regex.MatchString(line) {
				match := pattern.Regex.FindString(line)
				findings = append(findings, Finding{
					File:        path,
					Line:        lineNum + 1,
					Pattern:     pattern.Name,
					Match:       redact(match),
					Description: pattern.Description,
				})
			}
		}

		// Check advanced/semantic patterns
		for _, pattern := range GetAllAdvancedPatterns() {
			if pattern.Regex.MatchString(line) {
				match := pattern.Regex.FindString(line)
				findings = append(findings, Finding{
					File:        path,
					Line:        lineNum + 1,
					Pattern:     pattern.Name,
					Match:       redact(match),
					Description: pattern.Description,
				})
			}
		}

		// Check entropy
		if finding := checkHighEntropy(path, lineNum+1, line); finding != nil {
			findings = append(findings, *finding)
		}
	}

	return findings
}

// ScanDirectorySimple is a convenience wrapper with default options
func ScanDirectorySimple(rootPath string) ([]Finding, error) {
	scanner := NewDeepScanner(DefaultDeepScanOptions())
	return scanner.ScanDirectory(rootPath)
}
