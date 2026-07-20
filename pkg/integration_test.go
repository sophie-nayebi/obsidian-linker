package pkg

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// generateRealisticContent creates markdown-like content that references ALL other vault files.
// Every doc-NNNNNN file is mentioned in the content, simulating a fully-connected knowledge graph.
func generateRealisticContent(numFiles int) string {
	if numFiles <= 0 {
		return ""
	}

	var sb string
	sb = "## Overview\n\n"
	sb += "This document cross-references every note in the vault:\n\n"
	sb += "### All Related Notes\n\n"

	// Each file references every other file (including itself)
	for i := 0; i < numFiles; i++ {
		sb += fmt.Sprintf("- See also [[doc-%06d]]\n", i)
	}

	sb += "\n### Summary\n\n"
	sb += "This note links to all notes in the vault to build the knowledge graph.\n"

	return sb
}

// setupBenchmarkVault creates a realistic vault structure for benchmarking.
// Returns the vault directory path and the list of file names used as patterns.
func setupBenchmarkVault(b *testing.B, dir string, numFiles, contentPerFile int) []string {
	filenames := make([]string, 0, numFiles)

	subDirCount := 10
	for d := 0; d < subDirCount; d++ {
		subDir := filepath.Join(dir, fmt.Sprintf("vault-%03d", d))
		os.MkdirAll(subDir, 0755)

		start := d * (numFiles / subDirCount)
		if d == subDirCount-1 {
			start += numFiles%subDirCount
		}
		end := start + numFiles/subDirCount

		for f := start; f < end; f++ {
			name := fmt.Sprintf("doc-%06d", f)
			path := filepath.Join(subDir, name+".md")

			content := generateRealisticContent(numFiles)
			if len(content) > contentPerFile {
				content = content[:contentPerFile]
			}
			os.WriteFile(path, []byte(content), 0644)
			filenames = append(filenames, name)
		}
	}

	return filenames
}

// benchmarkAhoCorasickLinks runs the Aho-Corasick algorithm on the vault.
// For each file, searches ALL N patterns in one pass (realistic N² scenario).
func benchmarkAhoCorasickLinks(b *testing.B, vaultDir string, filenames []string) {
	files, err := Scan(vaultDir)
	if err != nil {
		b.Fatalf("Scan failed: %v", err)
	}

	ac := NewAhoCorasick(filenames)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, f := range files {
			content, err := os.ReadFile(f.Path)
			if err != nil {
				continue
			}
			newContent := string(content)
			if len(newContent) == 0 {
				continue
			}

			// AC searches ALL patterns in one pass — N² total work
			results := ac.Search(newContent)
			_ = results
		}
	}
}

// benchmarkCachedRegexLinks runs the cached-regex approach on the vault.
// For each file, checks ALL N patterns against the content (realistic N² scenario).
// This simulates the naive "check every pattern against every file" approach.
func benchmarkCachedRegexLinks(b *testing.B, vaultDir string, filenames []string) {
	files, err := Scan(vaultDir)
	if err != nil {
		b.Fatalf("Scan failed: %v", err)
	}

	// Build compiled patterns map with ALL patterns
	compiledPatterns := make([]*regexp.Regexp, len(filenames))
	for i, fn := range filenames {
		safeName := sanitizeNameForRegex(fn)
		compiledPatterns[i] = regexp.MustCompile("(?i)" + regexp.QuoteMeta(safeName) + "\\b")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, f := range files {
			content, err := os.ReadFile(f.Path)
			if err != nil {
				continue
			}
			newContent := string(content)
			if len(newContent) == 0 {
				continue
			}

			// Check ALL N patterns against this file's content — N² total work
			for _, p := range compiledPatterns {
				p.MatchString(newContent)
			}
		}
	}
}

// benchmarkCachedRegexN2 is the same as CachedRegex but explicitly names the N2 approach.
func benchmarkCachedRegexN2(b *testing.B, vaultDir string, filenames []string) {
	files, err := Scan(vaultDir)
	if err != nil {
		b.Fatalf("Scan failed: %v", err)
	}

	// Build compiled patterns map with ALL patterns
	compiledPatterns := make([]*regexp.Regexp, len(filenames))
	for i, fn := range filenames {
		safeName := sanitizeNameForRegex(fn)
		compiledPatterns[i] = regexp.MustCompile("(?i)" + regexp.QuoteMeta(safeName) + "\\b")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, f := range files {
			content, err := os.ReadFile(f.Path)
			if err != nil {
				continue
			}
			newContent := string(content)
			if len(newContent) == 0 {
				continue
			}

			// Check ALL N patterns against this file's content — N² total work
			for _, p := range compiledPatterns {
				p.MatchString(newContent)
			}
		}
	}
}

// --- Integration Benchmarks: Tiny Vault (~20 files, each references all 20) ---

func BenchmarkIntegration_TinyVault_20Files(b *testing.B) {
	testDir := b.TempDir()
	numFiles := 20
	contentPerFile := 512 // bytes

	filenames := setupBenchmarkVault(b, testDir, numFiles, contentPerFile)

	b.Run("AhoCorasick", func(b *testing.B) {
		benchmarkAhoCorasickLinks(b, testDir, filenames)
	})

	b.Run("CachedRegex", func(b *testing.B) {
		benchmarkCachedRegexLinks(b, testDir, filenames)
	})

	b.Run("CachedRegex_N2", func(b *testing.B) {
		benchmarkCachedRegexN2(b, testDir, filenames)
	})
}

// --- Integration Benchmarks: Small Vault (~50 files, each references all 50) ---

func BenchmarkIntegration_SmallVault_50Files(b *testing.B) {
	testDir := b.TempDir()
	numFiles := 50
	contentPerFile := 512 // bytes

	filenames := setupBenchmarkVault(b, testDir, numFiles, contentPerFile)

	b.Run("AhoCorasick", func(b *testing.B) {
		benchmarkAhoCorasickLinks(b, testDir, filenames)
	})

	b.Run("CachedRegex", func(b *testing.B) {
		benchmarkCachedRegexLinks(b, testDir, filenames)
	})

	b.Run("CachedRegex_N2", func(b *testing.B) {
		benchmarkCachedRegexN2(b, testDir, filenames)
	})
}

// --- Integration Benchmarks: Small Vault (~100 files, each references all 100) ---

func BenchmarkIntegration_SmallVault_100Files(b *testing.B) {
	testDir := b.TempDir()
	numFiles := 100
	contentPerFile := 1024 // bytes

	filenames := setupBenchmarkVault(b, testDir, numFiles, contentPerFile)

	b.Run("AhoCorasick", func(b *testing.B) {
		benchmarkAhoCorasickLinks(b, testDir, filenames)
	})

	b.Run("CachedRegex", func(b *testing.B) {
		benchmarkCachedRegexLinks(b, testDir, filenames)
	})

	b.Run("CachedRegex_N2", func(b *testing.B) {
		benchmarkCachedRegexN2(b, testDir, filenames)
	})
}

// --- Integration Benchmarks: Medium Vault (~500 files, each references all 500) ---

func BenchmarkIntegration_MediumVault_500Files(b *testing.B) {
	testDir := b.TempDir()
	numFiles := 500
	contentPerFile := 2048

	filenames := setupBenchmarkVault(b, testDir, numFiles, contentPerFile)

	b.Run("AhoCorasick", func(b *testing.B) {
		benchmarkAhoCorasickLinks(b, testDir, filenames)
	})

	b.Run("CachedRegex", func(b *testing.B) {
		benchmarkCachedRegexLinks(b, testDir, filenames)
	})

	b.Run("CachedRegex_N2", func(b *testing.B) {
		benchmarkCachedRegexN2(b, testDir, filenames)
	})
}

// --- Integration Benchmarks: Large Vault (~2000 files, each references all 2000) ---

func BenchmarkIntegration_LargeVault_2000Files(b *testing.B) {
	testDir := b.TempDir()
	numFiles := 2000
	contentPerFile := 4096

	filenames := setupBenchmarkVault(b, testDir, numFiles, contentPerFile)

	b.Run("AhoCorasick", func(b *testing.B) {
		benchmarkAhoCorasickLinks(b, testDir, filenames)
	})

	b.Run("CachedRegex", func(b *testing.B) {
		benchmarkCachedRegexLinks(b, testDir, filenames)
	})

	b.Run("CachedRegex_N2", func(b *testing.B) {
		benchmarkCachedRegexN2(b, testDir, filenames)
	})
}
