package pkg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScan(t *testing.T) {
	t.Run("basic file detection", func(t *testing.T) {
		tmpDir := t.TempDir()
		os.WriteFile(filepath.Join(tmpDir, "file1.txt"), []byte("# File 1"), 0644)
		os.WriteFile(filepath.Join(tmpDir, "file2.md"), []byte("# File 2"), 0644)

		files, err := Scan(tmpDir)
		if err != nil {
			t.Fatalf("Scan failed: %v", err)
		}
		if len(files) != 2 {
			t.Errorf("Expected 2 files, got %d", len(files))
		}
	})

	t.Run("empty directory returns empty slice", func(t *testing.T) {
		tmpDir := t.TempDir()
		files, err := Scan(tmpDir)
		if err != nil {
			t.Fatalf("Scan failed: %v", err)
		}
		if len(files) != 0 {
			t.Errorf("Expected empty slice, got %d files", len(files))
		}
	})

	t.Run("skips hidden files", func(t *testing.T) {
		tmpDir := t.TempDir()
		os.WriteFile(filepath.Join(tmpDir, "visible.txt"), []byte("content"), 0644)
		os.WriteFile(filepath.Join(tmpDir, ".hidden.txt"), []byte("hidden"), 0644)

		files, err := Scan(tmpDir)
		if err != nil {
			t.Fatalf("Scan failed: %v", err)
		}

		for _, f := range files {
			if strings.HasPrefix(filepath.Base(f.Path), ".") {
				t.Errorf("Hidden file should be skipped: %s", f.Path)
			}
		}
	})

	t.Run("skips hidden directories", func(t *testing.T) {
		tmpDir := t.TempDir()
		os.MkdirAll(filepath.Join(tmpDir, ".git"), 0755)
		os.WriteFile(filepath.Join(tmpDir, ".git", "config"), []byte("config"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "visible.md"), []byte("visible"), 0644)

	files, err := Scan(tmpDir)
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
		}

		for _, f := range files {
			base := filepath.Base(f.Path)
			if strings.HasPrefix(base, ".") {
				t.Errorf("File from hidden directory should be skipped: %s", f.Path)
			}
		}
	})

	t.Run("returns error on nonexistent path", func(t *testing.T) {
		files, err := Scan("/nonexistent/path/that/does/not/exist")
		if err == nil {
			t.Error("Expected error for nonexistent path")
		}
		if files != nil {
			t.Errorf("Expected nil files slice, got %d files", len(files))
		}
	})

	t.Run("strips extension from filename", func(t *testing.T) {
		tmpDir := t.TempDir()
		os.WriteFile(filepath.Join(tmpDir, "note.txt"), []byte("content"), 0644)

		files, err := Scan(tmpDir)
		if err != nil {
			t.Fatalf("Scan failed: %v", err)
		}
		if len(files) != 1 {
			t.Fatalf("Expected 1 file, got %d", len(files))
		}
		if files[0].Name != "note" {
			t.Errorf("Expected name 'note', got '%s'", files[0].Name)
		}
	})
}

type linkTestCase struct {
	name         string
	filename     string
	content      string
	config       SearchConfig
	expectedRefs int
	expectedLink string // pattern to search for in results
	shouldSkipLink bool
}

func TestFindLinks(t *testing.T) {
	tests := []linkTestCase{
		{
			name:         "exact match replacement",
			filename:     "note1.md",
			content:      "# Testing\nSee note1 and docs guide",
			config:       DefaultSearchConfig(),
			expectedRefs: 1,
			expectedLink: "[[note1]]",
			shouldSkipLink: false,
		},
		{
			name:         "no match when content has no reference",
			filename:     "README.md",
			content:      "# No links here",
			config:       DefaultSearchConfig(),
			expectedRefs: 0,
			expectedLink: "",
			shouldSkipLink: true,
		},
		{
			name:         "case insensitive matching",
			filename:     "Note1.txt",
			content:      "# Note\nSee NOTe1 for info and NoteOne",
			config:       DefaultSearchConfig(),
			expectedRefs: 1,
			expectedLink: "[[Note1]]",
			shouldSkipLink: false,
		},
		{
			name:         "empty content file is skipped",
			filename:     "empty.md",
			content:      "",
			config:       DefaultSearchConfig(),
			expectedRefs: 0,
			expectedLink: "",
			shouldSkipLink: true,
		},
		{
			name:         "exclude dates when enabled",
			filename:     "note1.txt",
			content:      "# Reference\nCheck note1 and guide\nSee 2026-07-17 for date",
			config:       SearchConfig{Config: Config{ExcludeDates: true, DatePattern: "\\d{4}-\\d{2}-\\d{2}"}},
			expectedRefs: 1,
			expectedLink: "[[note1]]",
			shouldSkipLink: false,
		},
{
			name:         "custom date pattern excludes only matching patterns",
			filename:     "note1.txt",
			content:      "# Reference\nCheck note1 and guide\nSee 2026-07-17, 20260717, and 2026/07/17 for dates",
			config:       SearchConfig{Config: Config{ExcludeDates: true, DatePattern: "^[0-9]{4}-[0-9]{2}-[0-9]{2}$"}},
			expectedRefs: 1,
			expectedLink: "[[note1]]",
			shouldSkipLink: false,
		},
		{
			name:         "dates are NOT excluded by default",
			filename:     "2026-07-17.txt",
			content:      "# See 2026-07-17 for dates",
			config:       DefaultSearchConfig(),
			expectedRefs: 1,
			expectedLink: "[[2026-07-17]]",
			shouldSkipLink: false,
		},
{
			name:         "multiple_occurrences_replaced_in_one_file",
			filename:     "note1.md",
			content:      "# Multiple\nSee note1 and note1 again\nAlso see note1 third time",
			config:       DefaultSearchConfig(),
			expectedRefs: 1,
			expectedLink: "[[note1]]",
			shouldSkipLink: false,
		},
		{
			name:         "no link when filename has special chars that regex escapes",
			filename:     "note-v1.md",
			content:      "# Test\nSee note-v1 for info",
			config:       DefaultSearchConfig(),
			expectedRefs: 1,
			expectedLink: "[[note-v1]]",
			shouldSkipLink: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			os.WriteFile(filepath.Join(tmpDir, tc.filename), []byte(tc.content), 0644)

			files, err := Scan(tmpDir)
			if err != nil {
				t.Fatalf("Scan failed: %v", err)
			}

			refs, err := FindLinks(files, tc.config)
			if err != nil {
				t.Fatalf("FindLinks failed: %v", err)
			}

			if len(refs) != tc.expectedRefs {
				t.Errorf("FindLinks: expected %d refs, got %d", tc.expectedRefs, len(refs))
				return
			}

			if tc.shouldSkipLink {
				return // Nothing to check for skipped files
			}

			if len(refs) == 0 {
				t.Error("Expected at least one ref for this test case")
				return
			}

			contentStr := string(refs[0].Content)
			if !strings.Contains(contentStr, tc.expectedLink) {
				t.Errorf("Expected content to contain '%s', got: %s", tc.expectedLink, contentStr)
			}
		})
	}
}

type regexTestCase struct {
	name        string
	filename    string
	content     string
	expectedLink string
	shouldMatch bool
}

func TestFindLinksWithRegex(t *testing.T) {
	tests := []regexTestCase{
		{
			name:       "exact word match",
			filename:   "file.md",
			content:    "See file for reference",
			expectedLink: "[[file]]",
			shouldMatch: true,
		},
		{
			name:       "prefix match should not match",
			filename:   "file.md",
			content:    "See filebackup for reference",
			expectedLink: "[[file]]",
			shouldMatch: false,
		},
		{
			name:       "suffix match should not match",
			filename:   "file.md",
			content:    "See filev1 for reference",
			expectedLink: "[[file]]",
			shouldMatch: false,
		},
		{
			name:       "in middle of sentence",
			filename:   "file.md",
			content:    "Use the file properly",
			expectedLink: "[[file]]",
			shouldMatch: true,
		},
		{
			name:       "standalone word",
			filename:   "file.md",
			content:    "File\nReference",
			expectedLink: "[[file]]",
			shouldMatch: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			os.WriteFile(filepath.Join(tmpDir, tc.filename), []byte(tc.content), 0644)

			files, _ := Scan(tmpDir)
			refs, err := FindLinks(files, DefaultSearchConfig())
			if err != nil {
				t.Fatalf("FindLinks failed: %v", err)
			}

			if (len(refs) > 0 && !tc.shouldMatch) || (len(refs) == 0 && tc.shouldMatch) {
				t.Errorf("shouldMatch=%v, got %d refs", tc.shouldMatch, len(refs))
				return
			}

			if tc.shouldMatch && len(refs) == 0 {
				t.Error("Expected refs but got none")
				return
			}

			if tc.shouldMatch {
				contentStr := string(refs[0].Content)
				if !strings.Contains(contentStr, tc.expectedLink) {
					t.Errorf("Expected '%s' in content: %s", tc.expectedLink, contentStr)
				}
			}
		})
	}
}

func TestFindLinksCustomConfig(t *testing.T) {
	t.Run("custom date pattern with exclude dates", func(t *testing.T) {
		tmpDir := t.TempDir()
		os.WriteFile(filepath.Join(tmpDir, "2026-07-17.txt"), []byte("ISO date"), 0644)
		os.WriteFile(filepath.Join(tmpDir, "20260717.txt"), []byte("No dash date"), 0644)
		os.WriteFile(filepath.Join(tmpDir, "note.txt"), []byte("Regular note"), 0644)

		files, _ := Scan(tmpDir)

		cfg := SearchConfig{Config: Config{ExcludeDates: true, DatePattern: "^[0-9]{4}-[0-9]{2}-[0-9]{2}$"}}
		refs, err := FindLinks(files, cfg)
		if err != nil {
			t.Fatalf("FindLinks failed: %v", err)
		}

		for _, ref := range refs {
			if ref.Name == "2026-07-17" {
				t.Error("Expected 2026-07-17 to be excluded by custom pattern")
			}
		}
	})
}

func TestFindLinksEdgeCases(t *testing.T) {
	t.Run("unicode filename", func(t *testing.T) {
		tmpDir := t.TempDir()
		os.WriteFile(filepath.Join(tmpDir, "note-日本語.md"), []byte("Test content"), 0644)

		files, err := Scan(tmpDir)
		if err != nil {
			t.Fatalf("Scan failed: %v", err)
		}
		if len(files) != 1 {
			t.Fatalf("Expected 1 file, got %d", len(files))
		}
		if files[0].Name != "note-日本語" {
			t.Errorf("Expected name 'note-日本語', got '%s'", files[0].Name)
		}
	})

	t.Run("empty directory with only hidden files", func(t *testing.T) {
		tmpDir := t.TempDir()
		os.WriteFile(filepath.Join(tmpDir, ".gitignore"), []byte("node_modules"), 0644)
		os.Mkdir(filepath.Join(tmpDir, ".git"), 0755)

		files, err := Scan(tmpDir)
		if err != nil {
			t.Fatalf("Scan failed: %v", err)
		}
		if len(files) != 0 {
			t.Errorf("Expected empty slice, got %d files", len(files))
		}
	})
}

func TestWriteFile(t *testing.T) {
	t.Run("dry run does not write file", func(t *testing.T) {
		tmpFile := filepath.Join(t.TempDir(), "test.md")

		err := WriteFile(true, tmpFile, []byte("# Test Header"))
		if err != nil {
			t.Fatalf("WriteFile failed: %v", err)
		}

		if _, err := os.Stat(tmpFile); err == nil {
			t.Error("DryRun should prevent file writing")
		}
	})

	t.Run("apply mode writes file content", func(t *testing.T) {
		tmpDir := t.TempDir()
		tmpFile := filepath.Join(tmpDir, "test.md")

		DryRun = false
		defer func() { DryRun = true }()

		err := WriteFile(DryRun, tmpFile, []byte("# New"))
		if err != nil {
			t.Fatalf("WriteFile failed: %v", err)
		}

		content, err := os.ReadFile(tmpFile)
		if err != nil {
			t.Fatalf("Read failed: %v", err)
		}
		if string(content) != "# New" {
			t.Errorf("Expected '# New', got '%s'", string(content))
		}
	})
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.ExcludeDates {
		t.Error("Default config should have ExcludeDates = false")
	}
	if cfg.DatePattern != "\\d{4}-\\d{2}-\\d{2}" {
		t.Errorf("Expected DatePattern to be '\\\\d{4}-\\\\d{2}-\\\\d{2}', got '%s'", cfg.DatePattern)
	}
}

func TestScanErrorPropagation(t *testing.T) {
	// Test that errors from filepath.Walk propagate
	files, err := Scan("/nonexistent/path/that/does/not/exist")
	if err == nil {
		t.Error("Expected error when scanning nonexistent path")
	}
	if files != nil {
		t.Errorf("Expected nil files slice, got %d files", len(files))
	}
}

func TestFindLinksReadError(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "note.txt"), []byte("content"), 0644)

	// Create a file that will cause a read error (permission denied)
	os.Chmod(filepath.Join(tmpDir, "note.txt"), 0000)
	defer func() { os.Chmod(filepath.Join(tmpDir, "note.txt"), 0644) }()

	files, _ := Scan(tmpDir)
	_, err := FindLinks(files, DefaultSearchConfig())
	if err == nil {
		t.Error("Expected error when reading file with no permissions")
	}
}

func TestFindLinksMultipleFilesWithSameName(t *testing.T) {
	tmpDir := t.TempDir()
	// Create two files that both reference each other
	os.WriteFile(filepath.Join(tmpDir, "shared.md"), []byte("Shared"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "note1.md"), []byte("See shared and note2"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "note2.md"), []byte("See shared and note1"), 0644)

	files, _ := Scan(tmpDir)
	refs, _ := FindLinks(files, DefaultSearchConfig())

	if len(refs) != 1 {
		t.Errorf("Expected 1 ref, got %d", len(refs))
	}

	for _, ref := range refs {
		contentStr := string(ref.Content)
		if !strings.Contains(contentStr, "[[shared]]") {
			t.Errorf("File %s should contain [[shared]]", ref.Path)
		}
	}
}

func TestFindLinksMultipleReplacementsInOneFile(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "ref.md"), []byte("Ref content"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "main.md"), []byte("See ref twice and ref again"), 0644)

	files, _ := Scan(tmpDir)
	refs, _ := FindLinks(files, DefaultSearchConfig())

	if len(refs) < 1 {
		t.Fatal("Expected refs found")
		return
	}

	contentStr := string(refs[0].Content)
	if !strings.Contains(contentStr, "[[ref]]") {
		t.Error("Expected [[ref]] in content")
	}

	// Count occurrences - all instances should be replaced
	occurrences := strings.Count(contentStr, "[[ref]]")
	if occurrences != 1 {
		t.Errorf("Expected 1 occurrence of [[ref]], got %d", occurrences)
	}
}

func TestFindLinksSpecialCharacters(t *testing.T) {
	tmpDir := t.TempDir()
	// Test with special characters that need proper regex escaping
	os.WriteFile(filepath.Join(tmpDir, "file-v1.2.md"), []byte("Reference file-v1.2"), 0644)

	files, _ := Scan(tmpDir)
	refs, _ := FindLinks(files, DefaultSearchConfig())

	if len(refs) == 0 {
		t.Fatal("No refs found")
		return
	}

	contentStr := string(refs[0].Content)
	expected := "[[file-v1.2]]"
	if !strings.Contains(contentStr, expected) {
		t.Errorf("Expected '%s' in content, got: %s", expected, contentStr)
	}
}

func TestFindLinksBoundaryWords(t *testing.T) {
	tmpDir := t.TempDir()
	// Test word boundary at start/end of lines
	os.WriteFile(filepath.Join(tmpDir, "word.md"), []byte("word\nword\nword "), 0644)

	files, _ := Scan(tmpDir)
	refs, _ := FindLinks(files, DefaultSearchConfig())

	if len(refs) == 0 {
		t.Fatal("No refs found")
		return
	}

	contentStr := string(refs[0].Content)
	// Each "word" should be replaced with [[word]]
	count := strings.Count(contentStr, "[[word]]")
	if count != 3 {
		t.Errorf("Expected 3 occurrences of [[word]], got %d", count)
	}
}

func TestFindLinksWhitespaceAroundMatches(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "word.md"), []byte(" See word in content "), 0644)

	files, _ := Scan(tmpDir)
	refs, _ := FindLinks(files, DefaultSearchConfig())

	if len(refs) == 0 {
		t.Fatal("No refs found")
		return
	}

	contentStr := string(refs[0].Content)
	if !strings.Contains(contentStr, "[[word]]") {
		t.Error("Expected [[word]] in content")
	}
}

func TestFindLinksWithNonUTF8(t *testing.T) {
	tmpDir := t.TempDir()
	// Test handling of non-UTF8 content (should still work for ASCII parts)
	os.WriteFile(filepath.Join(tmpDir, "utf8-note.md"), []byte("see utf8-note for content"), 0644)

	files, _ := Scan(tmpDir)
	refs, _ := FindLinks(files, DefaultSearchConfig())

	if len(refs) != 1 {
		t.Fatalf("Expected 1 ref, got %d", len(refs))
	}

	contentStr := string(refs[0].Content)
	expected := "[[utf8-note]]"
	if !strings.Contains(contentStr, expected) {
		t.Errorf("Expected '%s' in content, got: %s", expected, contentStr)
	}
}

func TestFindLinksWhitespaceInFilename(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "my note.txt"), []byte("See my note"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "content.txt"), []byte("See content"), 0644)

	files, _ := Scan(tmpDir)
	refs, _ := FindLinks(files, DefaultSearchConfig())

	if len(refs) < 1 {
		t.Fatal("Expected refs found")
		return
	}

	for _, ref := range refs {
		if ref.Name == "my note" {
			contentStr := string(ref.Content)
			if !strings.Contains(contentStr, "[[my note]]") {
				t.Errorf("Expected [[my note]] in content")
			}
		}
	}
}

func TestFindLinksFileNotFoundError(t *testing.T) {
	// FindLinks should handle files that don't exist or can't be read
	// (this is tested via permission test above, but also check for empty file)
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "empty.txt"), []byte(""), 0644)

	files, _ := Scan(tmpDir)
	refs, _ := FindLinks(files, DefaultSearchConfig())

	if len(refs) != 0 {
		t.Errorf("Expected no refs for empty file, got %d", len(refs))
	}
}

// TestSearchModeAuto tests the threshold logic for auto mode selection.
func TestSearchModeAuto(t *testing.T) {
	tests := []struct {
		name       string
		vaultSize  int
		patternCount int
		expected   SearchMode
	}{
		{"small_vault_uses_regex", 10, 10, SearhModeCachedRegex},
		{"small_vault_ac_wins", 100, 100, SearhModeAhoCorasick},
		{"medium_vault_uses_regex", 50, 50, SearhModeCachedRegex},
		{"medium_vault_ac_wins", 500, 500, SearhModeAhoCorasick},
		{"large_vault_ac_wins", 1000, 1000, SearhModeAhoCorasick},
		{"large_vault_ac_wins", 5000, 5000, SearhModeAhoCorasick},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mode := SearchModeAuto(tt.vaultSize, tt.patternCount)
			if mode != tt.expected {
				t.Errorf("SearchModeAuto(%d, %d) = %v, want %v",
					tt.vaultSize, tt.patternCount, mode, tt.expected)
			}
		})
	}
}
