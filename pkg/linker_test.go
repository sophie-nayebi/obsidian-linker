package pkg

import (
	"os"
	"strings"
	"testing"
)

func TestScan(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(tmpDir+"/file1.txt", []byte("# File 1"), 0644)
	
	files, err := Scan(tmpDir)
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	
	if len(files) == 0 {
		t.Error("Expected files to be found")
	}
	
	for _, f := range files {
		if !strings.HasPrefix(f.Path, tmpDir) {
			t.Errorf("File path should be under test dir: %s", f.Path)
		}
	}
}

func TestScanEmptyDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	files, _ := Scan(tmpDir)
	t.Logf("Scan returned %d files: %+v", len(files), files)
	if len(files) != 0 {
		t.Errorf("Expected empty file list for empty directory, got %d files", len(files))
	}
}

func TestFindLinksWithText(t *testing.T) {
	tmpDir := t.TempDir()
	testContent := "# Testing\nSee note1 and docs guide\nLink to NoteOne"
	os.WriteFile(tmpDir+"/note1.txt", []byte(testContent), 0644)

	files, _ := Scan(tmpDir)
	if len(files) == 0 {
		t.Fatal("Scan returned empty files")
	}

	refs, err := FindLinks(files, DefaultConfig())
	if err != nil {
		t.Fatalf("FindLinks failed: %v", err)
	}

	if len(refs) != 1 {
		t.Errorf("Expected 1 file with links, got %d", len(refs))
	}

	contentStr := string(refs[0].Content)
	idx := strings.Index(contentStr, "[[note1]]")
	if idx == -1 {
		t.Error("Expected link [[note1]] to be found")
	}
}

func TestFindLinksNoMatches(t *testing.T) {
	tmpDir := t.TempDir()
	testContent := "# No links here"
	os.WriteFile(tmpDir+"/README.md", []byte(testContent), 0644)

	files, _ := Scan(tmpDir)
	refs, _ := FindLinks(files, DefaultConfig())

	if len(refs) != 0 {
		t.Errorf("Expected no files with links, got %d", len(refs))
	}
}

func TestFindLinksCaseInsensitive(t *testing.T) {
	tmpDir := t.TempDir()
	testContent := "# Note\nSee NOTe1 for info and NoteOne"
	os.WriteFile(tmpDir+"/Note1.txt", []byte(testContent), 0644)

	files, _ := Scan(tmpDir)
	refs, _ := FindLinks(files, DefaultConfig())

	if len(refs) != 1 {
		t.Errorf("Expected 1 file with links, got %d", len(refs))
	}
	contentStr := string(refs[0].Content)
	idx := strings.Index(strings.ToLower(contentStr), "[[note1]]")
	if idx == -1 {
		t.Error("Expected [[note1]] in output (case insensitive)")
	}
}

func TestWriteFileDryRun(t *testing.T) {
	tmpFile := t.TempDir() + "/test.md"
	testContent := []byte("# Test Header")
	
	err := WriteFile(DryRun, tmpFile, testContent)
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	
	// Check if file was actually written (it shouldn't be with DryRun=true)
	content, _ := os.ReadFile(tmpFile)
	if len(content) > 0 && string(content) == "# Test Header" {
		t.Error("DryRun should prevent file writing")
	}
}

func TestWriteFileApply(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := tmpDir + "/test.md"
	os.WriteFile(tmpFile, []byte("# Old"), 0644)
	
	DryRun = false
	defer func() { DryRun = true }()
	
	err := WriteFile(DryRun, tmpFile, []byte("# New"))
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	
	content, _ := os.ReadFile(tmpFile)
	if string(content) != "# New" {
		t.Error("Expected file to be updated")
	}
}

func TestScanWithErrors(t *testing.T) {
	files, err := Scan("/nonexistent/path/that/does/not/exist")
	if err == nil {
		t.Error("Expected error when scanning nonexistent path")
	}
	if files != nil {
		t.Errorf("Expected nil files slice on error")
	}
}

func TestFindLinksEmptyContent(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(tmpDir+"/empty.md", []byte(""), 0644)

	files, _ := Scan(tmpDir)
	refs, _ := FindLinks(files, DefaultConfig())

	if len(refs) != 0 {
		t.Errorf("Expected no files from empty content, got %d", len(refs))
	}
}

func TestFindLinksMultipleMatches(t *testing.T) {
	tmpDir := t.TempDir()
	testContent := "# Reference\nCheck note1 and Guide\nAlso see NoteTwo"
	os.WriteFile(tmpDir+"/note1.txt", []byte(testContent), 0644)
	os.WriteFile(tmpDir+"/note2.txt", []byte(testContent), 0644)

	files, _ := Scan(tmpDir)
	refs, _ := FindLinks(files, DefaultConfig())

	if len(refs) < 1 {
		t.Errorf("Expected at least one file with links")
	}
	
	content := string(refs[0].Content)
	if !strings.Contains(content, "[[note1]]") {
		t.Error("Expected [[note1]] in content")
	}
}

func TestFindLinksExcludeDates(t *testing.T) {
	tmpDir := t.TempDir()
	testContent := "# Reference\nCheck note1 and guide\nSee 2026-07-17 for date"
	os.WriteFile(tmpDir+"/note1.txt", []byte(testContent), 0644)
	os.WriteFile(tmpDir+"/2026-07-17.txt", []byte("Date note"), 0644)

	files, _ := Scan(tmpDir)

	cfg := DefaultConfig()
	cfg.ExcludeDates = true
	refs, err := FindLinks(files, cfg)
	if err != nil {
		t.Fatalf("FindLinks failed: %v", err)
	}

	if len(refs) != 1 {
		t.Errorf("Expected 1 file with links (note1), got %d", len(refs))
	}

	contentStr := string(refs[0].Content)
	if strings.Contains(contentStr, "[[2026-07-17]]") {
		t.Error("Expected [[2026-07-17]] to be excluded")
	}

	idx := strings.Index(contentStr, "[[note1]]")
	if idx == -1 {
		t.Error("Expected [[note1]] link to be found")
	}
}

func TestFindLinksExcludeDatesCustomPattern(t *testing.T) {
	tmpDir := t.TempDir()
	testContent := "# Reference\nCheck note1 and guide\nSee 2026-07-17, 20260717, and 2026/07/17 for dates"
	os.WriteFile(tmpDir+"/note1.txt", []byte(testContent), 0644)
	os.WriteFile(tmpDir+"/2026-07-17.txt", []byte("ISO date"), 0644)
	os.WriteFile(tmpDir+"/20260717.txt", []byte("See 20260717"), 0644)

	files, _ := Scan(tmpDir)

cfg := Config{
		ExcludeDates: true,
		DatePattern:  "^[0-9]{4}-[0-9]{2}-[0-9]{2}$",
	}
	refs, err := FindLinks(files, cfg)
	if err != nil {
		t.Fatalf("FindLinks failed: %v", err)
	}

	if len(refs) != 2 {
		t.Errorf("Expected 2 files with links, got %d", len(refs))
	}

	for _, ref := range refs {
		if ref.Name == "2026-07-17" {
			t.Error("Expected 2026-07-17 to be excluded by pattern")
		}
	}
}

func TestFindLinksDefaultPattern(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(tmpDir+"/note1.txt", []byte("Hello note1"), 0644)
	os.WriteFile(tmpDir+"/2026-07-17.txt", []byte("Date note"), 0644)

	files, _ := Scan(tmpDir)
	refs, _ := FindLinks(files, DefaultConfig())

	if len(refs) == 2 {
		t.Error("Expected dates to NOT be excluded by default")
	}
}
