package scanner

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func createTestRepo(b *testing.B, files, secrets int) string {
	b.Helper()
	tmpDir := b.TempDir()
	for i := 0; i < files; i++ {
		name := filepath.Join(tmpDir, "file", "test", "test.go")
		os.MkdirAll(filepath.Dir(name), 0755)
		content := "package main\n\n// secret placeholder\n"
		os.WriteFile(name, []byte(content), 0644)
	}
	return tmpDir
}

func BenchmarkEngineScanSmallRepo(b *testing.B) {
	tmpDir := createTestRepo(b, 100, 50)
	defer os.RemoveAll(tmpDir)

	engine := NewEngine(EngineConfig{Concurrency: runtime.NumCPU()})

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, err := engine.ScanDirectory(context.Background(), tmpDir, ScanOptions{})
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEngineScanMediumRepo(b *testing.B) {
	tmpDir := createTestRepo(b, 1000, 500)
	defer os.RemoveAll(tmpDir)

	engine := NewEngine(EngineConfig{Concurrency: runtime.NumCPU()})

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, err := engine.ScanDirectory(context.Background(), tmpDir, ScanOptions{})
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEngineScanFile(b *testing.B) {
	tmpDir := b.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")
	content := []byte("const API_KEY = 'sk-live-1234567890abcdef'\nconst secret = 'password123'")
	os.WriteFile(testFile, content, 0644)
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = ScanFiles([]string{testFile})
	}
}
