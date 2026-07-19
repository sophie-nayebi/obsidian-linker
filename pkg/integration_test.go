package pkg

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// generateRealisticContent creates markdown-like content that references other vault files.
// The number of cross-references scales with numFiles so that each file references
// a significant fraction of the entire vault.
func generateRealisticContent(numFiles, refsPerFile int) string {
	if numFiles <= 0 || refsPerFile <= 0 {
		return ""
	}

	r := rand.New(rand.NewSource(42))

	var sb string
	sb = "## Overview\n\n"
	sb += "This document discusses the following concepts and links to related notes:\n\n"
	sb += "### Related Notes\n\n"

	// Build a pool of doc names to reference
	pool := make([]string, 0, numFiles)
	for i := 0; i < numFiles; i++ {
		pool = append(pool, fmt.Sprintf("doc-%06d", i))
	}

	// Write cross-references: randomly sample refsPerFile names (with replacement)
	for i := 0; i < refsPerFile; i++ {
		idx := r.Intn(len(pool))
		sb += fmt.Sprintf("- See also [[%s]]\n", pool[idx])
	}

	sb += "\n### Summary\n\n"
	sb += "These cross-references help build the knowledge graph across your vault.\n"

	return sb
}

// setupBenchmarkVault creates a realistic vault structure for benchmarking.
// Returns the vault directory path and the list of file names used as patterns.
func setupBenchmarkVault(b *testing.B, dir string, numFiles, refsPerFile, contentPerFile int) []string {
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
// For each file, searches ALL N patterns in one pass (realistic scenario).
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

			// AC searches ALL patterns in one pass
			results := ac.Search(newContent)
			_ = results
		}
	}
}

// benchmarkCachedRegexLinks runs the cached-regex approach on the vault.
// For each file, checks its OWN pattern against the content (matching actual FindLinks behavior).
// This is O(N) total work — same as Aho-Corasick but with N separate regex matches.
func benchmarkCachedRegexLinks(b *testing.B, vaultDir string) {
	files, err := Scan(vaultDir)
	if err != nil {
		b.Fatalf("Scan failed: %v", err)
	}

	// Build compiled patterns map
	compiledPatterns := make(map[string]*regexp.Regexp)
	for _, f := range files {
		safeName := sanitizeNameForRegex(f.Name)
		compiledPatterns[safeName] = regexp.MustCompile("(?i)" + regexp.QuoteMeta(safeName) + "\\b")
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

			// Check only this file's own pattern — O(1) per file
			pattern := compiledPatterns[sanitizeNameForRegex(f.Name)]
			if pattern != nil {
				pattern.MatchString(newContent)
			}
		}
	}
}

// benchmarkFullFindLinksInline runs the inline approach (compiles regex per-file).
func benchmarkFullFindLinksInline(b *testing.B, vaultDir string) {
	files, err := Scan(vaultDir)
	if err != nil {
		b.Fatalf("Scan failed: %v", err)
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

			baseName := string(f.Name)
			safeBaseName := sanitizeNameForRegex(baseName)
			pattern := regexp.MustCompile("(?i)" + regexp.QuoteMeta(safeBaseName) + "\\b")
			pattern.MatchString(newContent)
		}
	}
}

// --- Integration Benchmarks: Small Vault (~100 files, ~10 refs/file) ---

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
		benchmarkCachedRegexLinks(b, testDir)
	})

	b.Run("InlineRegex", func(b *testing.B) {
		benchmarkFullFindLinksInline(b, testDir)
	})
}

// --- Integration Benchmarks: Medium Vault (~500 files, ~20 refs/file) ---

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
		benchmarkCachedRegexLinks(b, testDir)
	})

	b.Run("InlineRegex", func(b *testing.B) {
		benchmarkFullFindLinksInline(b, testDir)
	})
}

// --- Integration Benchmarks: Large Vault (~2000 files, ~50 refs/file) ---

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
		benchmarkCachedRegexLinks(b, testDir)
	})

	b.Run("InlineRegex", func(b *testing.B) {
		benchmarkFullFindLinksInline(b, testDir)
	})
}
