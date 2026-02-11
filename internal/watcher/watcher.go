package watcher

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/azathsh/azath/internal/scanner"
	"github.com/fsnotify/fsnotify"
)

// Watcher monitors files for secrets in real-time with performance optimizations
type Watcher struct {
	fsWatcher     *fsnotify.Watcher
	config        WatcherConfig
	debounceTime  time.Duration

	// Debounce tracking
	pending   map[string]time.Time
	pendingMu sync.Mutex

	// Rate limiting
	lastScan     time.Time
	scanCount    int64
	rateLimitMu  sync.Mutex

	// Stats (using atomic for performance)
	filesScanned int64
	secretsFound int64
	alertsShown  int64
	filesSkipped int64

	// Control
	done      chan struct{}
	alertChan chan Alert
	paused    atomic.Bool
}

// Alert represents a real-time secret detection alert
type Alert struct {
	Timestamp time.Time
	File      string
	Findings  []scanner.Finding
	IsNew     bool
}

// WatcherConfig configures the watcher with performance options
type WatcherConfig struct {
	// Timing
	DebounceMs    int  // Debounce time in milliseconds
	RateLimitMs   int  // Minimum time between scans (0 = no limit)
	IdleAfterMs   int  // Enter idle mode after this time with no changes
	BatchSize     int  // Max files to scan in one batch

	// Filtering
	ExcludeDirs      []string // Directories to skip
	IncludeHidden    bool     // Include hidden files/dirs
	IncludeExts      []string // Only watch these extensions (empty = all)
	ExcludeExts      []string // Skip these extensions
	WatchConfigOnly  bool     // Only watch config files (.env, .yaml, .json, etc.)

	// Performance
	Verbose          bool
	LowResourceMode  bool // Reduce CPU usage at cost of latency
	MaxFileSize      int64 // Skip files larger than this (bytes)
}

// DefaultWatcherConfig returns sensible defaults optimized for workflows
func DefaultWatcherConfig() WatcherConfig {
	return WatcherConfig{
		DebounceMs:  500,
		RateLimitMs: 100, // Max 10 scans/second
		IdleAfterMs: 5000,
		BatchSize:   10,
		ExcludeDirs: []string{
			".git", "node_modules", "vendor", ".venv", "venv",
			"__pycache__", ".cache", "dist", "build", ".next",
			".nuxt", "coverage", ".terraform", "target", "bin",
			"obj", ".gradle", ".idea", ".vscode", ".vs",
		},
		IncludeHidden:   false,
		IncludeExts:     []string{}, // Watch all by default
		ExcludeExts:     []string{},
		WatchConfigOnly: false,
		Verbose:         false,
		LowResourceMode: false,
		MaxFileSize:     5 * 1024 * 1024, // 5MB
	}
}

// ConfigOnlyWatcherConfig returns config optimized for watching only config files
func ConfigOnlyWatcherConfig() WatcherConfig {
	config := DefaultWatcherConfig()
	config.WatchConfigOnly = true
	config.IncludeExts = []string{
		".env", ".yaml", ".yml", ".json", ".toml", ".ini",
		".cfg", ".conf", ".config", ".properties", ".xml",
	}
	config.DebounceMs = 300 // Faster for config files
	return config
}

// LowResourceWatcherConfig returns config optimized for minimal CPU impact
func LowResourceWatcherConfig() WatcherConfig {
	config := DefaultWatcherConfig()
	config.LowResourceMode = true
	config.DebounceMs = 1000     // 1 second debounce
	config.RateLimitMs = 500     // Max 2 scans/second
	config.IdleAfterMs = 10000   // Enter idle after 10 seconds
	config.BatchSize = 5
	return config
}

// New creates a new file watcher
func New(config WatcherConfig) (*Watcher, error) {
	fsWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("failed to create watcher: %w", err)
	}

	return &Watcher{
		fsWatcher:    fsWatcher,
		config:       config,
		debounceTime: time.Duration(config.DebounceMs) * time.Millisecond,
		pending:      make(map[string]time.Time),
		done:         make(chan struct{}),
		alertChan:    make(chan Alert, 100),
	}, nil
}

// Watch starts watching a directory recursively
func (w *Watcher) Watch(rootPath string) error {
	absPath, err := filepath.Abs(rootPath)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	dirCount := 0
	err = filepath.Walk(absPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		if info.IsDir() {
			if w.shouldSkipDir(info.Name(), path == absPath) {
				return filepath.SkipDir
			}

			if err := w.fsWatcher.Add(path); err != nil {
				if w.config.Verbose {
					fmt.Printf("⚠️  Could not watch: %s\n", path)
				}
			} else {
				dirCount++
			}
		}
		return nil
	})

	if w.config.Verbose {
		fmt.Printf("📁 Watching %d directories\n", dirCount)
	}

	return err
}

// WatchFile watches a single file (for targeted monitoring)
func (w *Watcher) WatchFile(filePath string) error {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("file not found: %w", err)
	}

	if info.IsDir() {
		return fmt.Errorf("path is a directory, use Watch() instead")
	}

	// Watch the parent directory but filter for this file
	dir := filepath.Dir(absPath)
	return w.fsWatcher.Add(dir)
}

// WatchFiles watches specific files
func (w *Watcher) WatchFiles(files []string) error {
	dirs := make(map[string]bool)
	for _, file := range files {
		absPath, err := filepath.Abs(file)
		if err != nil {
			continue
		}
		dirs[filepath.Dir(absPath)] = true
	}

	for dir := range dirs {
		if err := w.fsWatcher.Add(dir); err != nil {
			if w.config.Verbose {
				fmt.Printf("⚠️  Could not watch: %s\n", dir)
			}
		}
	}
	return nil
}

// shouldSkipDir checks if a directory should be skipped
func (w *Watcher) shouldSkipDir(name string, isRoot bool) bool {
	// Never skip root
	if isRoot {
		return false
	}

	// Skip hidden unless configured
	if !w.config.IncludeHidden && strings.HasPrefix(name, ".") {
		return true
	}

	// Check exclusion list
	for _, exclude := range w.config.ExcludeDirs {
		if name == exclude {
			return true
		}
	}

	return false
}

// shouldProcessFile checks if a file should be scanned
func (w *Watcher) shouldProcessFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}

	// Check file size
	if w.config.MaxFileSize > 0 && info.Size() > w.config.MaxFileSize {
		atomic.AddInt64(&w.filesSkipped, 1)
		return false
	}

	base := filepath.Base(path)
	ext := strings.ToLower(filepath.Ext(path))

	// Skip hidden files (except .env*)
	if !w.config.IncludeHidden && strings.HasPrefix(base, ".") {
		if !strings.HasPrefix(base, ".env") {
			return false
		}
	}

	// Config-only mode: only watch config files
	if w.config.WatchConfigOnly {
		configExts := []string{".env", ".yaml", ".yml", ".json", ".toml", ".ini", ".cfg", ".conf", ".properties", ".xml"}
		isConfig := false
		for _, ce := range configExts {
			if ext == ce || strings.HasPrefix(base, ".env") {
				isConfig = true
				break
			}
		}
		if !isConfig {
			return false
		}
	}

	// Check include extensions
	if len(w.config.IncludeExts) > 0 {
		matched := false
		for _, incExt := range w.config.IncludeExts {
			if ext == incExt || strings.HasPrefix(base, incExt) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// Check exclude extensions
	for _, excExt := range w.config.ExcludeExts {
		if ext == excExt {
			return false
		}
	}

	// Skip binary/media files
	if shouldSkipFile(path) {
		return false
	}

	return true
}

// Start begins processing file events
func (w *Watcher) Start() {
	interval := 100 * time.Millisecond
	if w.config.LowResourceMode {
		interval = 250 * time.Millisecond
	}

	go w.debounceProcessor(interval)
	go w.eventProcessor()
	go w.alertHandler()
}

// debounceProcessor processes debounced file events with rate limiting
func (w *Watcher) debounceProcessor(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-w.done:
			return
		case <-ticker.C:
			if !w.paused.Load() {
				w.processPendingFiles()
			}
		}
	}
}

// processPendingFiles scans files that have passed debounce threshold
func (w *Watcher) processPendingFiles() {
	w.pendingMu.Lock()

	now := time.Now()
	toProcess := make([]string, 0, w.config.BatchSize)

	for path, lastEvent := range w.pending {
		if now.Sub(lastEvent) >= w.debounceTime {
			toProcess = append(toProcess, path)
			delete(w.pending, path)

			// Respect batch size
			if len(toProcess) >= w.config.BatchSize {
				break
			}
		}
	}

	w.pendingMu.Unlock()

	// Rate limiting
	if w.config.RateLimitMs > 0 && len(toProcess) > 0 {
		w.rateLimitMu.Lock()
		elapsed := time.Since(w.lastScan)
		minInterval := time.Duration(w.config.RateLimitMs) * time.Millisecond
		if elapsed < minInterval {
			time.Sleep(minInterval - elapsed)
		}
		w.lastScan = time.Now()
		w.rateLimitMu.Unlock()
	}

	// Process files
	for _, path := range toProcess {
		if w.shouldProcessFile(path) {
			w.scanFile(path)
		}
	}
}

// scanFile scans a single file for secrets
func (w *Watcher) scanFile(path string) {
	atomic.AddInt64(&w.filesScanned, 1)

	findings := scanner.ScanFilesAdvanced([]string{path})

	if len(findings) > 0 {
		atomic.AddInt64(&w.secretsFound, int64(len(findings)))

		w.alertChan <- Alert{
			Timestamp: time.Now(),
			File:      path,
			Findings:  findings,
			IsNew:     true,
		}
	} else if w.config.Verbose {
		fmt.Printf("✓ %s (clean)\n", shortenPath(path))
	}
}

// eventProcessor handles fsnotify events
func (w *Watcher) eventProcessor() {
	for {
		select {
		case <-w.done:
			return
		case event, ok := <-w.fsWatcher.Events:
			if !ok {
				return
			}
			w.handleEvent(event)
		case err, ok := <-w.fsWatcher.Errors:
			if !ok {
				return
			}
			if w.config.Verbose {
				fmt.Printf("⚠️  Watch error: %v\n", err)
			}
		}
	}
}

// handleEvent processes a file system event
func (w *Watcher) handleEvent(event fsnotify.Event) {
	if !event.Has(fsnotify.Write) && !event.Has(fsnotify.Create) && !event.Has(fsnotify.Rename) {
		return
	}

	path := event.Name

	info, err := os.Stat(path)
	if err != nil {
		return
	}

	if info.IsDir() {
		if event.Has(fsnotify.Create) && !w.shouldSkipDir(info.Name(), false) {
			w.fsWatcher.Add(path)
		}
		return
	}

	// Quick filter before debouncing
	if !w.shouldProcessFile(path) {
		return
	}

	w.pendingMu.Lock()
	w.pending[path] = time.Now()
	w.pendingMu.Unlock()
}

// alertHandler displays alerts
func (w *Watcher) alertHandler() {
	for {
		select {
		case <-w.done:
			return
		case alert := <-w.alertChan:
			w.displayAlert(alert)
		}
	}
}

// displayAlert shows a real-time alert with Malazan theme
func (w *Watcher) displayAlert(alert Alert) {
	// Malazan theme colors
	const (
		AzathPurple = "\033[38;5;135m"
		AzathBright = "\033[38;5;177m"
		HoodRed     = "\033[38;5;196m"
		WarrenTeal  = "\033[38;5;37m"
		ChainGrey   = "\033[38;5;245m"
		Bold        = "\033[1m"
		Reset       = "\033[0m"
	)

	alertNum := atomic.AddInt64(&w.alertsShown, 1)

	fmt.Println()
	fmt.Printf("%s%s🏰 AZATH ALERT #%d%s - %s\n", AzathPurple, Bold, alertNum, Reset, alert.Timestamp.Format("15:04:05"))
	fmt.Printf("%s%s%s\n", AzathPurple, strings.Repeat("─", 60), Reset)
	fmt.Printf("   %s📁 File:%s %s\n", WarrenTeal, Reset, shortenPath(alert.File))
	fmt.Printf("   %s⛓️  Secrets Trapped:%s\n", HoodRed, Reset)

	for _, finding := range alert.Findings {
		icon, color := getSeverityStyle(finding.Pattern)
		lineInfo := ""
		if finding.Line > 0 {
			lineInfo = fmt.Sprintf(" %s(line %d)%s", ChainGrey, finding.Line, Reset)
		}
		fmt.Printf("      %s %s%s%s: %s%s\n", icon, color, finding.Pattern, Reset, finding.Match, lineInfo)
	}

	fmt.Println()
	fmt.Printf("   %s💡 Remove before the Azath traps it forever!%s\n", ChainGrey, Reset)
	fmt.Printf("%s%s%s\n", AzathPurple, strings.Repeat("═", 60), Reset)

	// Terminal bell
	fmt.Print("\a")
}

// Pause temporarily pauses scanning
func (w *Watcher) Pause() {
	w.paused.Store(true)
}

// Resume resumes scanning after pause
func (w *Watcher) Resume() {
	w.paused.Store(false)
}

// IsPaused returns whether the watcher is paused
func (w *Watcher) IsPaused() bool {
	return w.paused.Load()
}

// Stop stops the watcher
func (w *Watcher) Stop() {
	close(w.done)
	w.fsWatcher.Close()
}

// Stats returns watcher statistics
func (w *Watcher) Stats() (filesScanned, secretsFound, alertsShown, filesSkipped int64) {
	return atomic.LoadInt64(&w.filesScanned),
		atomic.LoadInt64(&w.secretsFound),
		atomic.LoadInt64(&w.alertsShown),
		atomic.LoadInt64(&w.filesSkipped)
}

// PrintStats prints current statistics
func (w *Watcher) PrintStats() {
	files, secrets, alerts, skipped := w.Stats()
	fmt.Printf("\n\033[1m📊 Session Stats:\033[0m\n")
	fmt.Printf("   Files scanned: %d | Skipped: %d\n", files, skipped)
	fmt.Printf("   Secrets found: %d | Alerts: %d\n", secrets, alerts)
}

// GetPendingCount returns number of files pending scan
func (w *Watcher) GetPendingCount() int {
	w.pendingMu.Lock()
	defer w.pendingMu.Unlock()
	return len(w.pending)
}

// Helper functions
func shouldSkipFile(path string) bool {
	skipExtensions := []string{
		".jpg", ".jpeg", ".png", ".gif", ".bmp", ".ico", ".webp", ".svg",
		".mp3", ".mp4", ".wav", ".avi", ".mov", ".mkv", ".flv",
		".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx",
		".zip", ".tar", ".gz", ".rar", ".7z", ".bz2",
		".exe", ".dll", ".so", ".dylib", ".bin", ".o", ".a",
		".woff", ".woff2", ".ttf", ".eot", ".otf",
		".min.js", ".min.css", ".map", ".bundle.js",
	}

	lower := strings.ToLower(path)
	for _, ext := range skipExtensions {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}

	base := filepath.Base(path)
	lockFiles := []string{
		"package-lock.json", "yarn.lock", "pnpm-lock.yaml",
		"go.sum", "Cargo.lock", "Gemfile.lock", "poetry.lock",
		"composer.lock", "Pipfile.lock",
	}
	for _, lock := range lockFiles {
		if base == lock {
			return true
		}
	}

	return false
}

func shortenPath(path string) string {
	if cwd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(cwd, path); err == nil && !strings.HasPrefix(rel, "..") {
			return rel
		}
	}
	return path
}

// getSeverityStyle returns Malazan-themed icon and color
func getSeverityStyle(pattern string) (string, string) {
	const (
		HoodRed     = "\033[38;5;196m"
		HoodCrimson = "\033[38;5;160m"
		DaruAmber   = "\033[38;5;208m"
		DaruGold    = "\033[38;5;214m"
	)

	critical := []string{"Password", "Private Key", "Secret", "Credential", "OAuth", "Webhook"}
	high := []string{"API Key", "Token", "Connection", "JWT", "Stripe", "AWS"}
	medium := []string{"Hostname", "Config", "Env", "URL"}

	for _, c := range critical {
		if strings.Contains(pattern, c) {
			return "☠️ ", HoodRed // Hood's touch
		}
	}
	for _, h := range high {
		if strings.Contains(pattern, h) {
			return "⚔️ ", HoodCrimson // Battle danger
		}
	}
	for _, m := range medium {
		if strings.Contains(pattern, m) {
			return "🔱", DaruAmber // Trident
		}
	}
	return "📜", DaruGold // Ancient scroll
}
