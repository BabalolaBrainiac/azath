// Package profiler provides performance profiling hooks for Azath.
//
// Profiling is designed to have minimal overhead when disabled:
//   - Zero-allocation fast paths for common operations
//   - Atomic operations for enabling/disabling at runtime
//   - Optional pprof-compatible output
//   - Custom metrics for business logic performance
//
// The profiler tracks:
//   - Scan duration and throughput
//   - Pattern matching performance
//   - Memory allocation patterns
//   - Goroutine contention points
//   - File I/O bottlenecks
//
// Example usage:
//
//	// Start profiling a scan
//	span := profiler.StartSpan("scan_directory", profiler.String("path", dir))
//	defer span.End()
//
//	// Record a metric
//	profiler.RecordMetric("files_scanned", float64(fileCount))
//
//	// Enable CPU profiling
//	profiler.StartCPUProfile("/tmp/azath-cpu.pprof")
//	defer profiler.StopCPUProfile()
package profiler

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
)

// Config configures profiler behavior
type Config struct {
	// Enabled controls whether profiling is active
	Enabled bool

	// CPUDir is the directory to write CPU profiles
	CPUDir string

	// MemDir is the directory to write memory profiles
	MemDir string

	// SampleRate controls how often to record samples (1 = every call)
	SampleRate int

	// MaxSpans is the maximum number of spans to keep in memory
	MaxSpans int
}

// DefaultConfig returns sensible defaults with profiling disabled
func DefaultConfig() Config {
	return Config{
		Enabled:    false,
		SampleRate: 1,
		MaxSpans:   10000,
	}
}

// Span represents a timed operation
type Span struct {
	Name      string
	StartTime time.Time
	EndTime   time.Time
	Tags      map[string]string
	parent    *Span
	children  []*Span
}

// Duration returns the span duration
func (s *Span) Duration() time.Duration {
	if s.EndTime.IsZero() {
		return time.Since(s.StartTime)
	}
	return s.EndTime.Sub(s.StartTime)
}

// End marks the span as complete
func (s *Span) End() {
	s.EndTime = time.Now()
}

// AddChild creates a child span
func (s *Span) AddChild(name string, tags ...Tag) *Span {
	child := &Span{
		Name:      name,
		StartTime: time.Now(),
		Tags:      make(map[string]string),
		parent:    s,
	}
	for _, tag := range tags {
		child.Tags[tag.Key] = tag.Value
	}
	s.children = append(s.children, child)
	return child
}

// Tag represents a span metadata tag
type Tag struct {
	Key   string
	Value string
}

// String creates a string tag
func String(key, value string) Tag {
	return Tag{Key: key, Value: value}
}

// Int creates an int tag
func Int(key string, value int) Tag {
	return Tag{Key: key, Value: fmt.Sprintf("%d", value)}
}

// Profiler manages performance profiling
type Profiler struct {
	config    Config
	enabled   atomic.Bool
	spans     []*Span
	spansMu   sync.RWMutex
	metrics   map[string]*Metric
	metricsMu sync.RWMutex
	cpuFile   *os.File
	cpuMu     sync.Mutex
}

// Metric represents a collected metric using atomic operations for thread safety
type Metric struct {
	Name   string
	count  atomic.Uint64
	sum    atomic.Uint64 // Store as uint64 bits of float64
	min    atomic.Uint64 // Store as uint64 bits of float64
	max    atomic.Uint64 // Store as uint64 bits of float64
	mu     sync.Mutex
	values []float64 // For percentile calculation (capped)
}

// Record adds a value to the metric
func (m *Metric) Record(value float64) {
	m.count.Add(1)

	// Store sum as float64 bits
	for {
		oldBits := m.sum.Load()
		oldSum := mathFloat64frombits(oldBits)
		newSum := oldSum + value
		if m.sum.CompareAndSwap(oldBits, mathFloat64bits(newSum)) {
			break
		}
	}

	// Update min
	for {
		oldBits := m.min.Load()
		oldMin := mathFloat64frombits(oldBits)
		if oldBits == 0 || value < oldMin {
			if m.min.CompareAndSwap(oldBits, mathFloat64bits(value)) {
				break
			}
		} else {
			break
		}
	}

	// Update max
	for {
		oldBits := m.max.Load()
		oldMax := mathFloat64frombits(oldBits)
		if value > oldMax {
			if m.max.CompareAndSwap(oldBits, mathFloat64bits(value)) {
				break
			}
		} else {
			break
		}
	}

	// Store value for percentile (capped to prevent memory growth)
	m.mu.Lock()
	if len(m.values) < 10000 {
		m.values = append(m.values, value)
	}
	m.mu.Unlock()
}

// Average returns the mean value
func (m *Metric) Average() float64 {
	count := m.count.Load()
	if count == 0 {
		return 0
	}
	sum := mathFloat64frombits(m.sum.Load())
	return sum / float64(count)
}

// Count returns the number of recorded values
func (m *Metric) Count() uint64 {
	return m.count.Load()
}

// Min returns the minimum value
func (m *Metric) Min() float64 {
	return mathFloat64frombits(m.min.Load())
}

// Max returns the maximum value
func (m *Metric) Max() float64 {
	return mathFloat64frombits(m.max.Load())
}

// Helper functions for float64 <-> uint64 conversion
func mathFloat64bits(f float64) uint64 {
	return *(*uint64)(unsafePtr(&f))
}

func mathFloat64frombits(b uint64) float64 {
	return *(*float64)(unsafePtr(&b))
}

func unsafePtr(p unsafe.Pointer) unsafe.Pointer {
	return p
}

// Global profiler instance
var (
	globalProfiler     *Profiler
	globalProfilerOnce sync.Once
)

// Initialize sets up the global profiler
func Initialize(config Config) {
	globalProfilerOnce.Do(func() {
		globalProfiler = &Profiler{
			config:  config,
			spans:   make([]*Span, 0, config.MaxSpans),
			metrics: make(map[string]*Metric),
		}
		globalProfiler.enabled.Store(config.Enabled)
	})
}

// Global returns the global profiler instance
func Global() *Profiler {
	if globalProfiler == nil {
		Initialize(DefaultConfig())
	}
	return globalProfiler
}

// Enabled returns whether profiling is enabled
func Enabled() bool {
	return Global().enabled.Load()
}

// SetEnabled enables or disables profiling at runtime
func SetEnabled(enabled bool) {
	Global().enabled.Store(enabled)
}

// StartSpan begins a new profiling span
func StartSpan(name string, tags ...Tag) *Span {
	return Global().StartSpan(name, tags...)
}

// StartSpan begins a new span
func (p *Profiler) StartSpan(name string, tags ...Tag) *Span {
	if !p.enabled.Load() {
		return &Span{Name: name, Tags: make(map[string]string)} // No-op span
	}

	span := &Span{
		Name:      name,
		StartTime: time.Now(),
		Tags:      make(map[string]string),
	}

	for _, tag := range tags {
		span.Tags[tag.Key] = tag.Value
	}

	p.spansMu.Lock()
	if len(p.spans) < p.config.MaxSpans {
		p.spans = append(p.spans, span)
	}
	p.spansMu.Unlock()

	return span
}

// RecordMetric records a numeric metric
func RecordMetric(name string, value float64) {
	Global().RecordMetric(name, value)
}

// RecordMetric records a metric value
func (p *Profiler) RecordMetric(name string, value float64) {
	if !p.enabled.Load() {
		return
	}

	p.metricsMu.RLock()
	metric, exists := p.metrics[name]
	p.metricsMu.RUnlock()

	if !exists {
		p.metricsMu.Lock()
		metric, exists = p.metrics[name]
		if !exists {
			metric = &Metric{Name: name}
			p.metrics[name] = metric
		}
		p.metricsMu.Unlock()
	}

	metric.Record(value)
}

// RecordDuration records the duration of an operation
func RecordDuration(name string, duration time.Duration) {
	RecordMetric(name+"_duration_ms", float64(duration.Milliseconds()))
}

// RecordCount records a count metric
func RecordCount(name string, count int) {
	RecordMetric(name+"_count", float64(count))
}

// StartCPUProfile begins CPU profiling
func StartCPUProfile(path string) error {
	return Global().StartCPUProfile(path)
}

// StartCPUProfile begins CPU profiling
func (p *Profiler) StartCPUProfile(path string) error {
	if !p.enabled.Load() {
		return nil
	}

	p.cpuMu.Lock()
	defer p.cpuMu.Unlock()

	if p.cpuFile != nil {
		return fmt.Errorf("CPU profiling already in progress")
	}

	// Ensure directory exists
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}

	if err := pprof.StartCPUProfile(f); err != nil {
		f.Close()
		return err
	}

	p.cpuFile = f
	return nil
}

// StopCPUProfile stops CPU profiling
func StopCPUProfile() error {
	return Global().StopCPUProfile()
}

// StopCPUProfile stops CPU profiling
func (p *Profiler) StopCPUProfile() error {
	p.cpuMu.Lock()
	defer p.cpuMu.Unlock()

	if p.cpuFile == nil {
		return nil
	}

	pprof.StopCPUProfile()
	p.cpuFile.Close()
	p.cpuFile = nil
	return nil
}

// WriteHeapProfile writes the current heap profile
func WriteHeapProfile(path string) error {
	if !Global().enabled.Load() {
		return nil
	}

	// Ensure directory exists
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	return pprof.WriteHeapProfile(f)
}

// GetMetrics returns all recorded metrics
func GetMetrics() map[string]MetricSnapshot {
	return Global().GetMetrics()
}

// GetMetrics returns a snapshot of all metrics
func (p *Profiler) GetMetrics() map[string]MetricSnapshot {
	p.metricsMu.RLock()
	defer p.metricsMu.RUnlock()

	result := make(map[string]MetricSnapshot, len(p.metrics))
	for name, metric := range p.metrics {
		result[name] = MetricSnapshot{
			Name:  name,
			Count: int64(metric.Count()),
			Sum:   mathFloat64frombits(metric.sum.Load()),
			Min:   metric.Min(),
			Max:   metric.Max(),
			Avg:   metric.Average(),
		}
	}
	return result
}

// MetricSnapshot is a read-only view of a metric
type MetricSnapshot struct {
	Name  string
	Count int64
	Sum   float64
	Min   float64
	Max   float64
	Avg   float64
}

// GetSpans returns all recorded spans
func GetSpans() []*Span {
	return Global().GetSpans()
}

// GetSpans returns a copy of all spans
func (p *Profiler) GetSpans() []*Span {
	p.spansMu.RLock()
	defer p.spansMu.RUnlock()

	result := make([]*Span, len(p.spans))
	copy(result, p.spans)
	return result
}

// Clear resets all recorded data
func Clear() {
	Global().Clear()
}

// Clear resets the profiler state
func (p *Profiler) Clear() {
	p.spansMu.Lock()
	p.spans = p.spans[:0]
	p.spansMu.Unlock()

	p.metricsMu.Lock()
	p.metrics = make(map[string]*Metric)
	p.metricsMu.Unlock()
}

// PrintReport prints a summary report to stdout
func PrintReport() {
	Global().PrintReport()
}

// PrintReport prints a formatted performance report
func (p *Profiler) PrintReport() {
	if !p.enabled.Load() {
		fmt.Println("Profiling is disabled")
		return
	}

	fmt.Println("\n=== Azath Performance Report ===\n")

	// Print metrics
	metrics := p.GetMetrics()
	if len(metrics) > 0 {
		fmt.Println("Metrics:")
		for name, m := range metrics {
			fmt.Printf("  %s:\n", name)
			fmt.Printf("    Count: %d\n", m.Count)
			fmt.Printf("    Avg:   %.2f\n", m.Avg)
			if m.Min != 0 || m.Max != 0 {
				fmt.Printf("    Min:   %.2f\n", m.Min)
				fmt.Printf("    Max:   %.2f\n", m.Max)
			}
		}
		fmt.Println()
	}

	// Print memory stats
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Println("Memory:")
	fmt.Printf("  Alloc:        %d KB\n", m.Alloc/1024)
	fmt.Printf("  TotalAlloc:   %d KB\n", m.TotalAlloc/1024)
	fmt.Printf("  Sys:          %d KB\n", m.Sys/1024)
	fmt.Printf("  NumGC:        %d\n", m.NumGC)
	fmt.Printf("  Goroutines:   %d\n", runtime.NumGoroutine())

	// Print top spans by duration
	p.spansMu.RLock()
	spans := make([]*Span, len(p.spans))
	copy(spans, p.spans)
	p.spansMu.RUnlock()

	if len(spans) > 0 {
		// Find longest spans
		fmt.Println("\nSlowest Operations:")

		// Simple bubble sort for top 5
		for i := 0; i < len(spans) && i < 5; i++ {
			maxIdx := i
			for j := i + 1; j < len(spans); j++ {
				if spans[j].Duration() > spans[maxIdx].Duration() {
					maxIdx = j
				}
			}
			spans[i], spans[maxIdx] = spans[maxIdx], spans[i]
		}

		for i := 0; i < len(spans) && i < 5; i++ {
			s := spans[i]
			fmt.Printf("  %s: %v\n", s.Name, s.Duration())
		}
	}

	fmt.Println("\n=== End Report ===\n")
}

// ProfileAndRun runs a function with CPU and memory profiling
func ProfileAndRun(cpuPath, memPath string, fn func()) error {
	if cpuPath != "" {
		if err := StartCPUProfile(cpuPath); err != nil {
			return err
		}
		defer StopCPUProfile()
	}

	fn()

	if memPath != "" {
		if err := WriteHeapProfile(memPath); err != nil {
			return err
		}
	}

	return nil
}
