package pkg

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// setupBenchmarkVault creates a realistic vault structure for benchmarking.
// Returns the vault directory path and the list of file names used as patterns.
func setupBenchmarkVault(b *testing.B, dir string, numFiles, filesPerDir, contentPerFile int) []string {
	var filenames []string

	// Create a sample content buffer
	content := make([]byte, contentPerFile)
	for i := range content {
		content[i] = 'a'
	}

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
			os.WriteFile(path, content, 0644)
			filenames = append(filenames, name)
		}
	}

	return filenames
}

// benchmarkAhoCorasickLinks runs the Aho-Corasick algorithm on the vault.
func benchmarkAhoCorasickLinks(b *testing.B, vaultDir string, filenames []string, cfg Config) {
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
func benchmarkCachedRegexLinks(b *testing.B, vaultDir string, filenames []string, cfg Config) {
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

			_ = sanitizeNameForRegex(f.Name)
			pattern := compiledPatterns[f.Name]
			if pattern != nil {
				pattern.MatchString(newContent)
			}
		}
	}
}

// benchmarkFullFindLinksInline runs the inline approach (compiles regex per-file).
func benchmarkFullFindLinksInline(b *testing.B, vaultDir string, cfg Config) {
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

// --- Integration Benchmarks: Small Vault (~100 files) ---

func BenchmarkIntegration_SmallVault_100Files(b *testing.B) {
	testDir := b.TempDir()
	numFiles := 100
	content := "doc-000000 content placeholder for benchmarking. This text is repeated to simulate real file content. The doc-000001 is the target pattern. We have doc-000002 and doc-000003 also appearing in content. And doc-000004 and doc-000005. doc-000000 appears again and doc-000006 also appears. doc-000007 doc-000008 doc-000009 doc-000000 again."
	os.WriteFile(filepath.Join(testDir, "readme.txt"), []byte(content), 0644)

	filenames := make([]string, numFiles)
	for i := 0; i < numFiles; i++ {
		filenames[i] = fmt.Sprintf("doc-%06d", i)
	}
	cfg := DefaultConfig()

	b.Run("AhoCorasick", func(b *testing.B) {
		benchmarkAhoCorasickLinks(b, testDir, filenames, cfg)
	})

	b.Run("CachedRegex", func(b *testing.B) {
		benchmarkCachedRegexLinks(b, testDir, filenames, cfg)
	})

	b.Run("InlineRegex", func(b *testing.B) {
		benchmarkFullFindLinksInline(b, testDir, cfg)
	})
}

// --- Integration Benchmarks: Medium Vault (~500 files) ---

func BenchmarkIntegration_MediumVault_500Files(b *testing.B) {
	testDir := b.TempDir()
	numFiles := 500
	content := "doc-000000 content placeholder for benchmarking. This text is repeated to simulate real file content. The doc-000001 is the target pattern. We have doc-000002 and doc-000003 also appearing in content. And doc-000004 and doc-000005. doc-000000 appears again and doc-000006 also appears. doc-000007 doc-000008 doc-000009 doc-000000 again."
	os.WriteFile(filepath.Join(testDir, "readme.txt"), []byte(content), 0644)

	filenames := make([]string, numFiles)
	for i := 0; i < numFiles; i++ {
		filenames[i] = fmt.Sprintf("doc-%06d", i)
	}
	cfg := DefaultConfig()

	b.Run("AhoCorasick", func(b *testing.B) {
		benchmarkAhoCorasickLinks(b, testDir, filenames, cfg)
	})

	b.Run("CachedRegex", func(b *testing.B) {
		benchmarkCachedRegexLinks(b, testDir, filenames, cfg)
	})

	b.Run("InlineRegex", func(b *testing.B) {
		benchmarkFullFindLinksInline(b, testDir, cfg)
	})
}

// --- Integration Benchmarks: Large Vault (~2000 files) ---

func BenchmarkIntegration_LargeVault_2000Files(b *testing.B) {
	testDir := b.TempDir()
	numFiles := 2000
	content := "doc-000000 content placeholder for benchmarking. This text is repeated to simulate real file content. The doc-000001 is the target pattern. We have doc-000002 and doc-000003 also appearing in content. And doc-000004 and doc-000005. doc-000000 appears again and doc-000006 also appears. doc-000007 doc-000008 doc-000009 doc-000000 again."
	os.WriteFile(filepath.Join(testDir, "readme.txt"), []byte(content), 0644)

	filenames := make([]string, numFiles)
	for i := 0; i < numFiles; i++ {
		filenames[i] = fmt.Sprintf("doc-%06d", i)
	}
	cfg := DefaultConfig()

	b.Run("AhoCorasick", func(b *testing.B) {
		benchmarkAhoCorasickLinks(b, testDir, filenames, cfg)
	})

	b.Run("CachedRegex", func(b *testing.B) {
		benchmarkCachedRegexLinks(b, testDir, filenames, cfg)
	})

	b.Run("InlineRegex", func(b *testing.B) {
		benchmarkFullFindLinksInline(b, testDir, cfg)
	})
}

// --- Integration Benchmarks: Very Large Vault (~5000 files) ---

func BenchmarkIntegration_VerbatimVault_5000Files(b *testing.B) {
	testDir := b.TempDir()
	numFiles := 5000
	content := "doc-000000 content placeholder for benchmarking. This text is repeated to simulate real file content. The doc-000001 is the target pattern. We have doc-000002 and doc-000003 also appearing in content. And doc-000004 and doc-000005. doc-000000 appears again and doc-000006 also appears. doc-000007 doc-000008 doc-000009 doc-000000 again."
	os.WriteFile(filepath.Join(testDir, "readme.txt"), []byte(content), 0644)

	filenames := make([]string, numFiles)
	for i := 0; i < numFiles; i++ {
		filenames[i] = fmt.Sprintf("doc-%06d", i)
	}
	cfg := DefaultConfig()

	b.Run("AhoCorasick", func(b *testing.B) {
		benchmarkAhoCorasickLinks(b, testDir, filenames, cfg)
	})

	b.Run("CachedRegex", func(b *testing.B) {
		benchmarkCachedRegexLinks(b, testDir, filenames, cfg)
	})

	b.Run("InlineRegex", func(b *testing.B) {
		benchmarkFullFindLinksInline(b, testDir, cfg)
	})
}
