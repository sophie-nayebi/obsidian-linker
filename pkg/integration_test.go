package pkg

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// generateRealisticContent creates a markdown-like content string that references
// other vault file names. The number of cross-references scales with numFiles.
// Each reference is a valid doc-NNNNNN pattern.
func generateRealisticContent(numFiles, refsPerFile int) string {
	if numFiles <= 0 || refsPerFile <= 0 {
		return ""
	}

	// Build a pool of doc names to reference
	pool := make([]string, 0, numFiles)
	for i := 0; i < numFiles; i++ {
		pool = append(pool, fmt.Sprintf("doc-%06d", i))
	}

	r := rand.New(rand.NewSource(42))
	var sb string
	sb = "## Overview\n\n"
	sb += "This document discusses the following concepts and links to related notes:\n\n"
	sb += "### Related Notes\n\n"

	// Write cross-references: randomly sample refsPerFile names (with replacement)
	// to simulate realistic vault content where each note references many others
	for i := 0; i < refsPerFile; i++ {
		idx := r.Intn(len(pool))
		sb += fmt.Sprintf("- See also [[%s]]\n", pool[idx])
	}

	// Add more content to make files substantial (simulating real notes)
	sb += "\n### Summary\n\n"
	sb += "These cross-references help build the knowledge graph across your vault.\n"
	sb += "The structure ensures each document is connected to multiple others.\n"

	// Pad with realistic-looking content
	sb += fmt.Sprintf("\nTotal cross-references in this note: %d\n", refsPerFile)
	sb += fmt.Sprintf("Vault size: %d files\n", numFiles)

	return sb
}

// setupBenchmarkVault creates a realistic vault structure for benchmarking.
// Returns the vault directory path and the list of file names used as patterns.
func setupBenchmarkVault(b *testing.B, dir string, numFiles, refsPerFile, contentPerFile int) []string {
	var filenames []string
	filenames = make([]string, 0, numFiles)

	// Create subdirectories (10 subdirs to simulate a real vault structure)
	subDirCount := 10
	for d := 0; d < subDirCount; d++ {
		subDir := filepath.Join(dir, fmt.Sprintf("vault-%03d", d))
		os.MkdirAll(subDir, 0755)

		// Distribute files across subdirectories
		start := d * (numFiles / subDirCount)
		if d == subDirCount-1 {
			start += numFiles%subDirCount
		}
		end := start + numFiles/subDirCount

		for f := start; f < end; f++ {
			name := fmt.Sprintf("doc-%06d", f)
			path := filepath.Join(subDir, name+".md")

			// Generate realistic content with cross-references that scale with vault size
			content := generateRealisticContent(numFiles, refsPerFile)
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
func benchmarkAhoCorasickLinks(b *testing.B, vaultDir string, filenames []string) {
	// Scan vault to get files
	files, err := Scan(vaultDir)
	if err != nil {
		b.Fatalf("Scan failed: %v", err)
	}

	// Build Aho-Corasick automaton from all file names
	ac := NewAhoCorasick(filenames)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Simulate the core loop: for each file, search its content
		for _, f := range files {
			content, err := os.ReadFile(f.Path)
			if err != nil {
				continue
			}
			newContent := string(content)
			if len(newContent) == 0 {
				continue
			}

			// Search using Aho-Corasick
			results := ac.Search(newContent)
			_ = results // Use results to prevent optimization
		}
	}
}

// benchmarkCachedRegexLinks runs the cached-regex approach on the vault.
func benchmarkCachedRegexLinks(b *testing.B, vaultDir string, filenames []string) {
	// Scan vault to get files
	files, err := Scan(vaultDir)
	if err != nil {
		b.Fatalf("Scan failed: %v", err)
	}

	// Build cached patterns map (same as FindLinksOptimized)
	compiledPatterns := make(map[string]*regexp.Regexp)
	for _, fn := range filenames {
		safeName := sanitizeNameForRegex(fn)
		compiledPatterns[fn] = regexp.MustCompile("(?i)" + regexp.QuoteMeta(safeName) + "\\b")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Simulate the core loop
		for _, f := range files {
			content, err := os.ReadFile(f.Path)
			if err != nil {
				continue
			}
			newContent := string(content)
			if len(newContent) == 0 {
				continue
			}

			pattern := compiledPatterns[f.Name]
			if pattern != nil {
				pattern.MatchString(newContent)
			}
		}
	}
}

// benchmarkFullFindLinksInline runs the inline approach (compiles regex per-file).
func benchmarkFullFindLinksInline(b *testing.B, vaultDir string) {
	// Scan vault to get files
	files, err := Scan(vaultDir)
	if err != nil {
		b.Fatalf("Scan failed: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Simulate FindLinks inline (compiles regex per-file)
		for _, f := range files {
			content, err := os.ReadFile(f.Path)
			if err != nil {
				continue
			}
			newContent := string(content)
			if len(newContent) == 0 {
				continue
			}

			baseName := string(f.Name)
			safeBaseName := sanitizeNameForRegex(baseName)
			pattern := regexp.MustCompile("(?i)" + regexp.QuoteMeta(safeBaseName) + "\\b")
			pattern.MatchString(newContent)
		}
	}
}

// --- Integration Benchmarks: Small Vault (~100 files, ~10 refs per file) ---

func BenchmarkIntegration_SmallVault_100Files(b *testing.B) {
	testDir := b.TempDir()
	numFiles := 100
	refsPerFile := 10
	contentPerFile := 1024 // bytes

	filenames := setupBenchmarkVault(b, testDir, numFiles, refsPerFile, contentPerFile)

	b.Run("AhoCorasick", func(b *testing.B) {
		benchmarkAhoCorasickLinks(b, testDir, filenames)
	})

	b.Run("CachedRegex", func(b *testing.B) {
		benchmarkCachedRegexLinks(b, testDir, filenames)
	})

	b.Run("InlineRegex", func(b *testing.B) {
		benchmarkFullFindLinksInline(b, testDir)
	})
}

// --- Integration Benchmarks: Medium Vault (~500 files, ~20 refs per file) ---

func BenchmarkIntegration_MediumVault_500Files(b *testing.B) {
	testDir := b.TempDir()
	numFiles := 500
	refsPerFile := 20
	contentPerFile := 2048

	filenames := setupBenchmarkVault(b, testDir, numFiles, refsPerFile, contentPerFile)

	b.Run("AhoCorasick", func(b *testing.B) {
		benchmarkAhoCorasickLinks(b, testDir, filenames)
	})

	b.Run("CachedRegex", func(b *testing.B) {
		benchmarkCachedRegexLinks(b, testDir, filenames)
	})

	b.Run("InlineRegex", func(b *testing.B) {
		benchmarkFullFindLinksInline(b, testDir)
	})
}

// --- Integration Benchmarks: Large Vault (~2000 files, ~50 refs per file) ---

func BenchmarkIntegration_LargeVault_2000Files(b *testing.B) {
	testDir := b.TempDir()
	numFiles := 2000
	refsPerFile := 50
	contentPerFile := 4096

	filenames := setupBenchmarkVault(b, testDir, numFiles, refsPerFile, contentPerFile)

	b.Run("AhoCorasick", func(b *testing.B) {
		benchmarkAhoCorasickLinks(b, testDir, filenames)
	})

	b.Run("CachedRegex", func(b *testing.B) {
		benchmarkCachedRegexLinks(b, testDir, filenames)
	})

	b.Run("InlineRegex", func(b *testing.B) {
		benchmarkFullFindLinksInline(b, testDir)
	})
}

// --- Integration Benchmarks: Very Large Vault (~5000 files, ~100 refs per file) ---

func BenchmarkIntegration_VerbatimVault_5000Files(b *testing.B) {
	testDir := b.TempDir()
	numFiles := 5000
	refsPerFile := 100
	contentPerFile := 8192

	filenames := setupBenchmarkVault(b, testDir, numFiles, refsPerFile, contentPerFile)

	b.Run("AhoCorasick", func(b *testing.B) {
		benchmarkAhoCorasickLinks(b, testDir, filenames)
	})

	b.Run("CachedRegex", func(b *testing.B) {
		benchmarkCachedRegexLinks(b, testDir, filenames)
	})

	b.Run("InlineRegex", func(b *testing.B) {
		benchmarkFullFindLinksInline(b, testDir)
	})
}
