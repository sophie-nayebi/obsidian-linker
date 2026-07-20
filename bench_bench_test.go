package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/obsidian-linker/obsidian-linker/pkg"
)

// --- Setup helper: generate test vault files ---

func setupTestVault(b *testing.B, dir string, numFiles int) []string {
	filenames := make([]string, 0, numFiles)
	for i := 0; i < numFiles; i++ {
		name := fmt.Sprintf("doc_%d", i)
		path := filepath.Join(dir, name+".md")
		content := fmt.Sprintf("## %s\n\nSee [[doc_%d]] and [[doc_0]]\n", name, i)
		os.WriteFile(path, []byte(content), 0644)
		filenames = append(filenames, name)
	}
	return filenames
}

// --- Micro-benchmark: scan only ---

func BenchmarkScan20(b *testing.B) {
	dir := b.TempDir()
	_ = setupTestVault(b, dir, 20)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = pkg.Scan(dir)
	}
}

func BenchmarkScan50(b *testing.B) {
	dir := b.TempDir()
	_ = setupTestVault(b, dir, 50)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = pkg.Scan(dir)
	}
}

func BenchmarkScan100(b *testing.B) {
	dir := b.TempDir()
	_ = setupTestVault(b, dir, 100)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = pkg.Scan(dir)
	}
}

func BenchmarkScan500(b *testing.B) {
	dir := b.TempDir()
	_ = setupTestVault(b, dir, 500)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = pkg.Scan(dir)
	}
}

// --- Micro-benchmark: AC search (find links) ---

func benchmarkACFindLinks(b *testing.B, dir string, numFiles int) {
	cfg := pkg.SearchConfig{SearchMode: pkg.SearhModeAhoCorasick}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		files, err := pkg.Scan(dir)
		if err != nil {
			continue
		}
		_, _ = pkg.FindLinks(files, cfg)
	}
}

func benchmarkRegexFindLinks(b *testing.B, dir string, numFiles int) {
	cfg := pkg.SearchConfig{SearchMode: "cached-regex"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		files, err := pkg.Scan(dir)
		if err != nil {
			continue
		}
		_, _ = pkg.FindLinks(files, cfg)
	}
}

func BenchmarkAC20(b *testing.B)  { dir := b.TempDir(); _ = setupTestVault(b, dir, 20); benchmarkACFindLinks(b, dir, 20) }
func BenchmarkAC50(b *testing.B)  { dir := b.TempDir(); _ = setupTestVault(b, dir, 50); benchmarkACFindLinks(b, dir, 50) }
func BenchmarkAC100(b *testing.B) { dir := b.TempDir(); _ = setupTestVault(b, dir, 100); benchmarkACFindLinks(b, dir, 100) }
func BenchmarkAC500(b *testing.B) { dir := b.TempDir(); _ = setupTestVault(b, dir, 500); benchmarkACFindLinks(b, dir, 500) }

func BenchmarkRegex20(b *testing.B)  { dir := b.TempDir(); _ = setupTestVault(b, dir, 20); benchmarkRegexFindLinks(b, dir, 20) }
func BenchmarkRegex50(b *testing.B)  { dir := b.TempDir(); _ = setupTestVault(b, dir, 50); benchmarkRegexFindLinks(b, dir, 50) }
func BenchmarkRegex100(b *testing.B) { dir := b.TempDir(); _ = setupTestVault(b, dir, 100); benchmarkRegexFindLinks(b, dir, 100) }
func BenchmarkRegex500(b *testing.B) { dir := b.TempDir(); _ = setupTestVault(b, dir, 500); benchmarkRegexFindLinks(b, dir, 500) }
