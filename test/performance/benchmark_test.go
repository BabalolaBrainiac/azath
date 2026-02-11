package performance

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/azathsh/azath/internal/scanner"
)

// BenchmarkScanSmallRepository benchmarks scanning 100 files
func BenchmarkScanSmallRepository(b *testing.B) {
	tmpDir := setupBenchmarkRepo(b, 100)

	files, _ := filepath.Glob(filepath.Join(tmpDir, "*.go"))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = scanner.ScanFiles(files)
	}
}

// BenchmarkScanMediumRepository benchmarks scanning 1,000 files
func BenchmarkScanMediumRepository(b *testing.B) {
	tmpDir := setupBenchmarkRepo(b, 1000)

	files, _ := filepath.Glob(filepath.Join(tmpDir, "*.go"))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = scanner.ScanFiles(files)
	}
}

// BenchmarkScanLargeRepository benchmarks scanning 10,000 files
func BenchmarkScanLargeRepository(b *testing.B) {
	if testing.Short() {
		b.Skip("Skipping large repository benchmark in short mode")
	}

	tmpDir := setupBenchmarkRepo(b, 10000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ds := scanner.NewDeepScanner(scanner.DefaultDeepScanOptions())
		_, _ = ds.ScanDirectory(tmpDir)
	}
}

// BenchmarkDeepScan benchmarks the deep scanner
func BenchmarkDeepScan(b *testing.B) {
	tmpDir := setupBenchmarkRepo(b, 1000)

	opts := scanner.DefaultDeepScanOptions()
	ds := scanner.NewDeepScanner(opts)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ds.ScanDirectory(tmpDir)
	}
}

// BenchmarkPatternMatching benchmarks pattern matching performance
func BenchmarkPatternMatching(b *testing.B) {
	content := generateMixedContent(100)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, pattern := range scanner.DefaultPatterns {
			_ = pattern.Regex.MatchString(content)
		}
	}
}

// BenchmarkEntropyCalculation benchmarks entropy calculation
func BenchmarkEntropyCalculation(b *testing.B) {
	testStrings := []string{
		"short",
		"aBcD3fGhIjK4mNoPqRs5uVwXyZ6abcdef",
		"sk-test-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, s := range testStrings {
			_ = scanner.Base64Entropy(s)
			_ = scanner.HexEntropy(s)
		}
	}
}

// BenchmarkMemoryUsage tests memory allocation
func BenchmarkMemoryUsage(b *testing.B) {
	b.ReportAllocs()

	tmpDir := setupBenchmarkRepo(b, 1000)
	files, _ := filepath.Glob(filepath.Join(tmpDir, "*.go"))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = scanner.ScanFiles(files)
	}
}

// BenchmarkConcurrentScanning benchmarks concurrent vs sequential scanning
func BenchmarkConcurrentScanning(b *testing.B) {
	tmpDir := setupBenchmarkRepo(b, 500)
	files, _ := filepath.Glob(filepath.Join(tmpDir, "*.go"))

	b.Run("Concurrent", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = scanner.ScanFiles(files)
		}
	})
}

// BenchmarkConfigFileScanning benchmarks scanning config files
func BenchmarkConfigFileScanning(b *testing.B) {
	tmpDir := b.TempDir()

	// Create various config files
	configs := map[string]string{
		".env": `
STRIPE_KEY=sk_test_EXAMPLE_KEY_1234567890
GITHUB_TOKEN=ghp_EXAMPLETOKEN12345678901234567890
DATABASE_URL=postgres://user:password@localhost/db
`,
		"config.json": `{
	"api_key": "sk-test-EXAMPLE-KEY-1234567890",
	"database": {
		"password": "db_secret_123"
	}
}`,
		"config.yaml": `
database:
  password: "yaml_password_123"
api:
  key: "api_key_12345678901234567890"
`,
	}

	for name, content := range configs {
		path := filepath.Join(tmpDir, name)
		os.WriteFile(path, []byte(content), 0644)
	}

	cs := scanner.NewConfigScanner()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for name := range configs {
			path := filepath.Join(tmpDir, name)
			_ = cs.ScanConfigFile(path)
		}
	}
}

// BenchmarkFileDiscovery benchmarks the file discovery phase
func BenchmarkFileDiscovery(b *testing.B) {
	tmpDir := setupBenchmarkRepo(b, 1000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = filepath.Walk(tmpDir, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return nil
			}
			// Simulate checking if file should be skipped
			// Check if file should be skipped (internal function)
			return nil
		})
	}
}

// TestScanningPerformance tests that scanning meets performance requirements
func TestScanningPerformance(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// Create test repository
	tmpDir := setupBenchmarkRepo(t, 100)

	// Measure scan time
	start := time.Now()
	files, _ := filepath.Glob(filepath.Join(tmpDir, "*.go"))
	_ = scanner.ScanFiles(files)
	duration := time.Since(start)

	// Should scan 100 files in less than 100ms
	if duration > 100*time.Millisecond {
		t.Errorf("Scanning 100 files took %v, expected < 100ms", duration)
	}

	t.Logf("Scanned 100 files in %v", duration)
}

// TestMemoryEfficiency tests memory usage during scanning
func TestMemoryEfficiency(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping memory test in short mode")
	}

	var m1, m2 runtime.MemStats

	// Create test repository
	tmpDir := setupBenchmarkRepo(t, 1000)
	files, _ := filepath.Glob(filepath.Join(tmpDir, "*.go"))

	// Measure memory before
	runtime.GC()
	runtime.ReadMemStats(&m1)

	// Scan
	_ = scanner.ScanFiles(files)

	// Measure memory after
	runtime.ReadMemStats(&m2)

	// Memory increase should be reasonable (< 100MB for 1000 files)
	memIncrease := m2.TotalAlloc - m1.TotalAlloc
	if memIncrease > 100*1024*1024 {
		t.Errorf("Memory increase too large: %d MB", memIncrease/(1024*1024))
	}

	t.Logf("Memory increase: %d MB", memIncrease/(1024*1024))
}

// TestConcurrentSafety tests thread safety of scanner
func TestConcurrentSafety(t *testing.T) {
	tmpDir := setupBenchmarkRepo(t, 100)
	files, _ := filepath.Glob(filepath.Join(tmpDir, "*.go"))

	// Run multiple scans concurrently
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			_ = scanner.ScanFiles(files)
			done <- true
		}()
	}

	// Wait for all to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

// TestThroughput tests scanning throughput
func TestThroughput(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping throughput test in short mode")
	}

	sizes := []int{10, 50, 100, 500}
	for _, size := range sizes {
		t.Run(fmt.Sprintf("%d_files", size), func(t *testing.T) {
			tmpDir := setupBenchmarkRepo(t, size)
			files, _ := filepath.Glob(filepath.Join(tmpDir, "*.go"))

			start := time.Now()
			_ = scanner.ScanFiles(files)
			duration := time.Since(start)

			throughput := float64(size) / duration.Seconds()
			t.Logf("Scanned %d files in %v (%.2f files/sec)", size, duration, throughput)
		})
	}
}

// Helper functions

func setupBenchmarkRepo(t testing.TB, fileCount int) string {
	t.Helper()
	tmpDir := t.TempDir()

	// Create files with various content
	for i := 0; i < fileCount; i++ {
		var content string
		switch i % 5 {
		case 0:
			content = fmt.Sprintf(`const apiKey = "sk-test-EXAMPLE-KEY-1234567890%d"`, i)
		case 1:
			content = fmt.Sprintf(`const awsKey = "AKIAIOSFODNN7EXAMPLE%d"`, i)
		case 2:
			content = fmt.Sprintf(`const password = "password_%d_secret"`, i)
		case 3:
			content = `// Safe file with no secrets
func helper() {
	return "safe"
}`
		case 4:
			content = fmt.Sprintf(`const githubToken = "ghp_EXAMPLETOKEN12345678901234567890%d"`, i)
		}

		filename := filepath.Join(tmpDir, fmt.Sprintf("file%d.go", i))
		if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
	}

	return tmpDir
}

func generateMixedContent(lines int) string {
	var content string
	for i := 0; i < lines; i++ {
		switch i % 7 {
		case 0:
			content += fmt.Sprintf("const apiKey = \"sk-test-EXAMPLE-KEY-1234567890%d\"\n", i)
		case 1:
			content += fmt.Sprintf("const awsKey = \"AKIAIOSFODNN7EXAMPLE%d\"\n", i)
		case 2:
			content += fmt.Sprintf("const password = \"password_%d_secret\"\n", i)
		case 3:
			content += fmt.Sprintf("// Comment line %d\n", i)
		case 4:
			content += fmt.Sprintf("func helper%d() {{ return %d }}\n", i, i)
		case 5:
			content += fmt.Sprintf(`const jwt%d = "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.%d"`+"\n", i, i)
		case 6:
			content += fmt.Sprintf(`const dbUrl%d = "postgres://user:pass@localhost:5432/db%d"`+"\n", i, i)
		}
	}
	return content
}

// We need to export ShouldSkip for testing
// This is a workaround - in production, you might want to export it or test differently
func init() {
	// Make sure the scanner package is initialized
	_ = scanner.DefaultPatterns
}
