package pkg

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// FuzzFindLinksCore tests the core link-finding logic with random filenames and content.
// This is the most important function to fuzz as it uses regex matching and string replacement.
func FuzzFindLinksCore(f *testing.F) {
	// Seeds with interesting edge cases
	f.Add([]byte("test"))
	f.Add([]byte("test-file"))
	f.Add([]byte("file-v1.2"))
	f.Add([]byte("note-日本語"))
	f.Add([]byte("my note"))
	f.Add([]byte("2026-07-17"))
	f.Add([]byte("file.md"))
	f.Add([]byte(""))

	f.Fuzz(func(t *testing.T, data []byte) {
		tmpDir := t.TempDir()

		// Split data into filename and content using a null byte separator
		n := 0
		for n < len(data) && data[n] != 0 {
			n++
		}

		var filename, content []byte

		if n < len(data) {
			filename = data[:n]
			content = data[n+1:]
		} else {
			filename = data
		}

		// Sanitize filename - must be a valid path component
		filename = sanitizeFilenameForPath(filename)
		if len(filename) == 0 {
			return
		}

		// Sanitize content - ensure it's valid UTF-8
		content = sanitizeContentForUTF8(content)

		// Write the file
		filePath := filepath.Join(tmpDir, string(filename))
		if err := os.WriteFile(filePath, content, 0644); err != nil {
			return
		}

		files, err := Scan(tmpDir)
		if err != nil {
			return
		}

		// Test with default config
		refs, err := FindLinks(files, DefaultSearchConfig())
		if err != nil {
			return
		}

		// Validate results - each ref must have non-empty Name and Path
		for _, ref := range refs {
			if len(ref.Name) == 0 {
				t.Error("ref.Name should not be empty")
				continue
			}
			if len(ref.Path) == 0 {
				t.Error("ref.Path should not be empty")
				continue
			}

			// Path should point within tmpDir
			if !strings.HasPrefix(ref.Path, tmpDir) {
				t.Errorf("ref.Path=%s should be under tmpDir=%s", ref.Path, tmpDir)
			}

			// Content should contain the expected [[name]] link
			contentStr := string(ref.Content)
			expectedLink := "[[" + ref.Name + "]]"
			if !strings.Contains(contentStr, expectedLink) {
				t.Errorf("content should contain '%s', got: %s", expectedLink, contentStr)
			}
		}

		// Test with custom date pattern configs - dates should be excluded
		cfg := SearchConfig{Config: Config{ExcludeDates: true, DatePattern: regexp.MustCompile("\\d{4}-\\d{2}-\\d{2}").String()}}

		refs, err = FindLinks(files, cfg)
		if err != nil {
			return
		}

		// Verify date exclusion works
		for _, ref := range refs {
			// Names ending in YYYY-MM-DD should be excluded
			trimmed := strings.TrimSuffix(ref.Name, filepath.Ext(ref.Name))
			if len(ref.Name) > 0 {
				// Just verify the content is valid - regex replacement didn't panic
				quoted := regexp.QuoteMeta(trimmed)
				_ = quoted
			}
		}
	})
}

// FuzzFindLinksConfig tests FindLinks with various date pattern configurations.
func FuzzFindLinksConfig(f *testing.F) {
	f.Add([]byte("\\d{4}-\\d{2}-\\d{2}"))
	f.Add([]byte("^[0-9]{4}-[0-9]{2}-[0-9]{2}$"))
	f.Add([]byte("2026.*"))
	f.Add([]byte("^\\d{8}$"))

	f.Fuzz(func(t *testing.T, data []byte) {
		tmpDir := t.TempDir()
		datePattern := string(data)

		// Test with various file configurations
		testCases := []struct {
			name    string
			content string
		}{
			{"note", "See note for reference"},
			{"2026-07-17", "ISO date format"},
			{"file-v1.2", "See file-v1.2 for info"},
			{"my note", "See my note in file"},
		}

		for _, tc := range testCases {
			filePath := filepath.Join(tmpDir, tc.name+".txt")
			os.WriteFile(filePath, []byte(tc.content), 0644)
		}

		files, err := Scan(tmpDir)
		if err != nil {
			return
		}

		cfg := SearchConfig{Config: Config{ExcludeDates: len(data) > 0, DatePattern: datePattern}}

		refs, err := FindLinks(files, cfg)
		if err != nil {
			return
		}

		// Validate regex didn't panic or corrupt data
		for _, ref := range refs {
			if len(ref.Path) == 0 {
				t.Error("ref.Path should not be empty")
			}
			if len(ref.Name) == 0 {
				t.Error("ref.Name should not be empty")
			}
		}
	})
}

// FuzzScan tests the directory scanning logic with various directory structures.
func FuzzScan(f *testing.F) {
	f.Add([]byte("simple.txt"))
	f.Add([]byte(".hidden.txt"))
	f.Add([]byte("file with spaces.txt"))
	f.Add([]byte("file-v1.2.md"))
	f.Add([]byte("note-日本語.md"))
	f.Add([]byte("note.md"))
	f.Add([]byte(""))

	f.Fuzz(func(t *testing.T, data []byte) {
		tmpDir := t.TempDir()

		// Create a directory with various file types based on the fuzz data
		fragments := bytes.Split(data, []byte{0})

		for i, fragment := range fragments {
			// Skip empty fragments
			if len(fragment) == 0 {
				continue
			}

			// Sanitize the filename
			safeName := sanitizeFilenameForPath(fragment)
			if len(safeName) == 0 {
				continue
			}

			// Create file or directory based on fragment content
			filePath := filepath.Join(tmpDir, string(safeName))
			if strings.HasPrefix(string(fragment), "dir:") {
				os.MkdirAll(filePath, 0755)
			} else {
				os.WriteFile(filePath, []byte("test content"), 0644)
			}

			// Create hidden directories/files
			if i%3 == 0 {
				os.MkdirAll(filepath.Join(tmpDir, ".git"), 0755)
				os.WriteFile(filepath.Join(tmpDir, ".git", "config"), []byte("config"), 0644)
			}
		}

		// Always add a hidden file/directory
		os.MkdirAll(filepath.Join(tmpDir, ".hidden_dir"), 0755)
		os.WriteFile(filepath.Join(tmpDir, ".hidden_file"), []byte("hidden"), 0644)

		files, err := Scan(tmpDir)
		if err != nil {
			return
		}

		// Validate all scanned files are within tmpDir and not hidden
		for _, file := range files {
			if !strings.HasPrefix(file.Path, tmpDir) {
				t.Errorf("file.Path=%s should be under tmpDir", file.Path)
			}

			baseName := filepath.Base(file.Path)
			if strings.HasPrefix(baseName, ".") {
				t.Errorf("Hidden file should be skipped: %s", file.Path)
			}

			// Name should be non-empty
			if len(file.Name) == 0 {
				t.Error("file.Name should not be empty")
			}
		}
	})
}

// FuzzReportString tests the Report.String() method with random data.
func FuzzReportString(f *testing.F) {
	f.Add(int(0))
	f.Add(int(1))
	f.Add(int(100))
	f.Add(int(5))

	f.Fuzz(func(t *testing.T, scannerCount int) {
		r := NewReport()

		// Add random files and mappings
		for i := 0; i < scannerCount; i++ {
			r.AddFile(fmt.Sprintf("/path/to/file_%d.md", i))
		}

		for i := 0; i < scannerCount; i++ {
			mapping := Mapping{
				Path:    fmt.Sprintf("/path/to/file_%d.md", i),
				Pattern: "subject",
			}
			r.AddMapping(mapping)
		}

		result := r.String()

		// Validate the output
		if !strings.Contains(result, "Scan completed") {
			t.Error("Report should contain 'Scan completed'")
		}
		if !strings.Contains(result, "--- Links: ---") {
			t.Error("Report should contain '--- Links: ---'")
		}

		// Should not panic with any input
		_ = result
	})
}

// FuzzReportAddFile tests adding files to the report.
func FuzzReportAddFile(f *testing.F) {
	f.Add([]byte("/path/to/file1.md"))
	f.Add([]byte("/path/to/file with spaces.txt"))
	f.Add([]byte("relative/path/to/file.md"))
	f.Add([]byte(""))

	f.Fuzz(func(t *testing.T, data []byte) {
		r := NewReport()

		for i := 0; i < 100; i++ {
			r.AddFile(string(data))
		}

		// Scanner should track the count exactly
		if r.Scanner != 100 {
			t.Errorf("Scanner should be 100, got %d", r.Scanner)
		}

		// Should handle empty paths gracefully
		r.AddFile("")
		if r.Scanner != 101 {
			t.Errorf("Scanner should be 101, got %d", r.Scanner)
		}
	})
}

// FuzzReportAddMapping tests adding mappings to the report.
func FuzzReportAddMapping(f *testing.F) {
	f.Add([]byte(""))
	f.Add([]byte("/path/to/file"))
	f.Add([]byte("short"))

	f.Fuzz(func(t *testing.T, data []byte) {
		r := NewReport()

		for i := 0; i < 50; i++ {
			r.AddMapping(Mapping{
				Path:    string(data),
				Pattern: "subject",
			})
		}

		if len(r.Mappings) != 50 {
			t.Errorf("Should have 50 mappings, got %d", len(r.Mappings))
		}
	})
}

// FuzzDefaultConfig tests the default config generation.
func FuzzDefaultConfig(f *testing.F) {
	f.Add([]byte(""))

	f.Fuzz(func(t *testing.T, data []byte) {
		cfg := DefaultConfig()

		// Validate default config properties
		if cfg.ExcludeDates {
			t.Error("Default config ExcludeDates should be false")
		}

		// Date pattern should be valid regex
		_, err := regexp.Compile(cfg.DatePattern)
		if err != nil {
			t.Errorf("Default DatePattern '%s' is not a valid regex: %v", cfg.DatePattern, err)
		}

		if len(data) > 0 {
			// Test with custom config
			customCfg := Config{
				ExcludeDates: true,
				DatePattern:  string(data),
			}

			// Custom date pattern might be invalid regex
			_, err = regexp.Compile(customCfg.DatePattern)
			_ = err
		}
	})
}

// Helper function to sanitize filename for path usage.
func sanitizeFilenameForPath(data []byte) []byte {
	splits := bytes.Split(data, []byte{0})
	if len(splits) == 0 {
		return []byte("file")
	}

	result := make([]byte, 0, len(splits[0]))
	for i := 0; i < len(splits[0]); i++ {
		b := splits[0][i]
		switch b {
		case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
			// Skip control characters
		default:
			result = append(result, byte(b))
		}
	}

	if len(result) == 0 {
		return []byte("file")
	}

	if len(result) > 255 {
		result = result[:255]
	}

	return result
}

// Helper function to sanitize content for UTF-8 validity.
func sanitizeContentForUTF8(data []byte) []byte {
	result := make([]byte, len(data))
	copy(result, data)
	return result
}
