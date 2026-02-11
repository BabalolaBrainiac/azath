// Package scanner provides benchmark tests for the scanning engine.
//
// Run benchmarks:
//
//	go test -bench=. -benchmem ./internal/scanner/
//
// Run with CPU profiling:
//
//	go test -bench=BenchmarkPool -cpuprofile=cpu.prof ./internal/scanner/
//	go tool pprof cpu.prof
//
// Run with memory profiling:
//
//	go test -bench=BenchmarkPool -memprofile=mem.prof ./internal/scanner/
//	go tool pprof mem.prof
package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// BenchmarkScanSmallRepo benchmarks scanning a small repository (100 files)
func BenchmarkScanSmallRepo(b *testing.B) {
	tmpDir := createTestRepo(b, 100, 50)
	defer os.RemoveAll(tmpDir)

	pool := NewPool(PoolConfig{
		NumWorkers:       runtime.NumCPU(),
		EnableMemoryPool: true,
	})
	defer pool.Close()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		findings, err := pool.ScanDirectory(tmpDir)
		if err != nil {
			b.Fatal(err)
		}
		_ = findings
	}

	b.ReportMetric(float64(b.Elapsed())/float64(b.N)/1e6, "ms/op")
}

// BenchmarkScanMediumRepo benchmarks scanning a medium repository (1,000 files)
func BenchmarkScanMediumRepo(b *testing.B) {
	tmpDir := createTestRepo(b, 1000, 100)
	defer os.RemoveAll(tmpDir)

	pool := NewPool(PoolConfig{
		NumWorkers:       runtime.NumCPU(),
		EnableMemoryPool: true,
	})
	defer pool.Close()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		findings, err := pool.ScanDirectory(tmpDir)
		if err != nil {
			b.Fatal(err)
		}
		_ = findings
	}

	b.ReportMetric(float64(b.Elapsed())/float64(b.N)/1e6, "ms/op")
}

// BenchmarkScanLargeRepo benchmarks scanning a large repository (10,000 files)
func BenchmarkScanLargeRepo(b *testing.B) {
	tmpDir := createTestRepo(b, 10000, 200)
	defer os.RemoveAll(tmpDir)

	pool := NewPool(PoolConfig{
		NumWorkers:       runtime.NumCPU(),
		EnableMemoryPool: true,
	})
	defer pool.Close()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		findings, err := pool.ScanDirectory(tmpDir)
		if err != nil {
			b.Fatal(err)
		}
		_ = findings
	}

	b.ReportMetric(float64(b.Elapsed())/float64(b.N)/1e6, "ms/op")
}

// BenchmarkPoolConfig compares different pool configurations
func BenchmarkPoolConfig(b *testing.B) {
	tmpDir := createTestRepo(b, 1000, 100)
	defer os.RemoveAll(tmpDir)

	configs := []struct {
		name       string
		workers    int
		memPool    bool
		batchSize  int
	}{
		{"SingleWorker", 1, true, 10},
		{"HalfCPU", runtime.NumCPU() / 2, true, 10},
		{"FullCPU", runtime.NumCPU(), true, 10},
		{"DoubleCPU", runtime.NumCPU() * 2, true, 10},
		{"NoMemPool", runtime.NumCPU(), false, 10},
		{"LargeBatch", runtime.NumCPU(), true, 100},
	}

	for _, cfg := range configs {
		b.Run(cfg.name, func(b *testing.B) {
			pool := NewPool(PoolConfig{
				NumWorkers:       cfg.workers,
				EnableMemoryPool: cfg.memPool,
				BatchSize:        cfg.batchSize,
			})
			defer pool.Close()

			b.ResetTimer()
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				findings, err := pool.ScanDirectory(tmpDir)
				if err != nil {
					b.Fatal(err)
				}
				_ = findings
			}
		})
	}
}

// BenchmarkScanFile benchmarks scanning individual files
func BenchmarkScanFile(b *testing.B) {
	// Create test file with various secrets
	content := generateTestFileContent(100, true)
	tmpFile, err := os.CreateTemp("", "azath-bench-*.go")
	if err != nil {
		b.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(content); err != nil {
		b.Fatal(err)
	}
	tmpFile.Close()

	pool := NewPool(DefaultPoolConfig())
	defer pool.Close()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		findings, err := pool.ScanFile(tmpFile.Name())
		if err != nil {
			b.Fatal(err)
		}
		_ = findings
	}
}

// BenchmarkPatternMatching benchmarks regex pattern performance
func BenchmarkPatternMatching(b *testing.B) {
	lines := []string{
		`const apiKey = "sk-abc123def456ghi789jkl012mno345pqr678stu"`,
		`export const AWS_ACCESS_KEY = "AKIAIOSFODNN7EXAMPLE"`,
		`password = "super_secret_password_123!"`,
		`Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9`,
		`const dbUrl = "postgres://user:pass@localhost:5432/mydb"`,
		`github_token: ghp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`,
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		for _, line := range lines {
			for _, pattern := range DefaultPatterns {
				if pattern.Regex.MatchString(line) {
					_ = pattern.Regex.FindString(line)
				}
			}
		}
	}
}

// BenchmarkEntropyCalculation benchmarks entropy calculation
func BenchmarkEntropyCalculation(b *testing.B) {
	testStrings := []string{
		"abcdefghijklmnopqrstuvwxyz",
		"aabbccddeeffgghhiijjkkllmmnnooppqqrrssttuuvvwwxxyyzz",
		"sk-abcdefghijklmnopqrstuvwxyz123456",
		"AKIAIOSFODNN7EXAMPLE",
		"super_secret_password_with_high_entropy_12345!@#$%",
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		for _, s := range testStrings {
			_ = calculateEntropy(s)
		}
	}
}

// BenchmarkParallelScanning benchmarks parallel vs sequential scanning
func BenchmarkParallelScanning(b *testing.B) {
	tmpDir := createTestRepo(b, 500, 100)
	defer os.RemoveAll(tmpDir)

	b.Run("Sequential", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var findings []Finding
			filepath.Walk(tmpDir, func(path string, info os.FileInfo, err error) error {
				if err != nil || info.IsDir() {
					return nil
				}
				if f := scanFile(path); len(f) > 0 {
					findings = append(findings, f...)
				}
				return nil
			})
			_ = findings
		}
	})

	b.Run("Parallel", func(b *testing.B) {
		pool := NewPool(PoolConfig{
			NumWorkers:       runtime.NumCPU(),
			EnableMemoryPool: true,
		})
		defer pool.Close()

		for i := 0; i < b.N; i++ {
			findings, err := pool.ScanDirectory(tmpDir)
			if err != nil {
				b.Fatal(err)
			}
			_ = findings
		}
	})
}

// BenchmarkMemoryPool benchmarks memory pool efficiency
func BenchmarkMemoryPool(b *testing.B) {
	tmpDir := createTestRepo(b, 1000, 100)
	defer os.RemoveAll(tmpDir)

	b.Run("WithPool", func(b *testing.B) {
		pool := NewPool(PoolConfig{
			NumWorkers:       runtime.NumCPU(),
			EnableMemoryPool: true,
		})
		defer pool.Close()

		b.ResetTimer()
		b.ReportAllocs()

		for i := 0; i < b.N; i++ {
			findings, err := pool.ScanDirectory(tmpDir)
			if err != nil {
				b.Fatal(err)
			}
			_ = findings
		}
	})

	b.Run("WithoutPool", func(b *testing.B) {
		pool := NewPool(PoolConfig{
			NumWorkers:       runtime.NumCPU(),
			EnableMemoryPool: false,
		})
		defer pool.Close()

		b.ResetTimer()
		b.ReportAllocs()

		for i := 0; i < b.N; i++ {
			findings, err := pool.ScanDirectory(tmpDir)
			if err != nil {
				b.Fatal(err)
			}
			_ = findings
		}
	})
}

// ═══════════════════════════════════════════════════════════════════════════════
// Helper Functions
// ═══════════════════════════════════════════════════════════════════════════════

// createTestRepo creates a temporary test repository
func createTestRepo(b testing.TB, numFiles, linesPerFile int) string {
	b.Helper()

	tmpDir, err := os.MkdirTemp("", "azath-bench-*")
	if err != nil {
		b.Fatal(err)
	}

	// Create files with realistic content
	for i := 0; i < numFiles; i++ {
		dir := filepath.Join(tmpDir, fmt.Sprintf("module%d", i%10))
		if err := os.MkdirAll(dir, 0755); err != nil {
			b.Fatal(err)
		}

		filename := filepath.Join(dir, fmt.Sprintf("file%d.go", i))
		content := generateTestFileContent(linesPerFile, i%3 == 0) // Every 3rd file has secrets

		if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
			b.Fatal(err)
		}
	}

	return tmpDir
}

// generateTestFileContent creates realistic source code content
func generateTestFileContent(lines int, includeSecrets bool) string {
	var content strings.Builder

	content.WriteString("package main\n\n")
	content.WriteString("import \"fmt\"\n\n")

	secretLines := []string{
		`const apiKey = "sk-abcdefghijklmnopqrstuvwxyz123456"`,
		`var AWS_ACCESS_KEY = "AKIAIOSFODNN7EXAMPLE"`,
		`password := "super_secret_password_123!"`,
		`token := "ghp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"`,
		`const dbURL = "postgres://user:pass@localhost:5432/db"`,
	}

	normalLines := []string{
		`fmt.Println("Hello, World!")`,
		`x := 42`,
		`func helper() { return }`,
		`// This is a comment`,
		`type Config struct { Name string }`,
	}

	for i := 0; i < lines; i++ {
		if includeSecrets && i%5 == 0 {
			content.WriteString(secretLines[i%len(secretLines)])
		} else {
			content.WriteString(normalLines[i%len(normalLines)])
		}
		content.WriteString("\n")
	}

	return content.String()
}

// getBenchmarkMetrics returns performance metrics from a benchmark
func getBenchmarkMetrics(b *testing.B, pool *Pool) BenchmarkMetrics {
	return BenchmarkMetrics{
		Duration:     b.Elapsed(),
		Allocations:  b.AllocsPerOp(),
		BytesPerOp:   b.AllocedBytesPerOp(),
		PoolMetrics:  pool.GetMetrics(),
	}
}

// BenchmarkMetrics captures comprehensive benchmark data
type BenchmarkMetrics struct {
	Duration     time.Duration
	Allocations  int64
	BytesPerOp   int64
	PoolMetrics  PoolMetricsSnapshot
}

// ═══════════════════════════════════════════════════════════════════════════════
// Performance Targets Verification
// ═══════════════════════════════════════════════════════════════════════════════

// TestPerformanceTargets verifies that performance targets are met
func TestPerformanceTargets(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	t.Run("SmallRepo_Sub100ms", func(t *testing.T) {
		tmpDir := createTestRepo(t, 100, 50)
		defer os.RemoveAll(tmpDir)

		pool := NewPool(DefaultPoolConfig())
		defer pool.Close()

		start := time.Now()
		_, err := pool.ScanDirectory(tmpDir)
		if err != nil {
			t.Fatal(err)
		}
		duration := time.Since(start)

		if duration > 100*time.Millisecond {
			t.Errorf("Scan took %v, expected < 100ms", duration)
		}
	})

	t.Run("MediumRepo_Sub500ms", func(t *testing.T) {
		tmpDir := createTestRepo(t, 1000, 100)
		defer os.RemoveAll(tmpDir)

		pool := NewPool(DefaultPoolConfig())
		defer pool.Close()

		start := time.Now()
		_, err := pool.ScanDirectory(tmpDir)
		if err != nil {
			t.Fatal(err)
		}
		duration := time.Since(start)

		if duration > 500*time.Millisecond {
			t.Errorf("Scan took %v, expected < 500ms", duration)
		}
	})
}
