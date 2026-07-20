package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/obsidian-linker/obsidian-linker/pkg"
)

func TestIntegrationScanAndFindLinks(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test structure
	subdir := filepath.Join(tmpDir, "doc")
	os.MkdirAll(subdir, 0755)

	// Reference file that contains links to other files
	content := "# Testing Links\nSee my-note and the guide"
	os.WriteFile(filepath.Join(tmpDir, "my-note.md"), []byte("My Note Content"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "guide.md"), []byte("Guide Content"), 0644)
	os.WriteFile(subdir+"/note1.md", []byte(content), 0644)

	files, err := pkg.Scan(tmpDir)
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	if len(files) == 0 {
		t.Error("Expected files to be found")
	}

	refs, err := pkg.FindLinks(files, pkg.DefaultSearchConfig())
	if err != nil {
		t.Fatalf("FindLinks failed: %v", err)
	}

	// Verify guide.md was modified (contains "guide" in its content)
	if len(refs) == 0 {
		t.Error("Expected at least one file with links")
	}

	contentStr := string(refs[0].Content)
	if !strings.Contains(contentStr, "[[guide]]") {
		t.Errorf("Expected [[guide]] in output, got: %s", contentStr)
	}
}

func TestIntegrationNestedDirectories(t *testing.T) {
	tmpDir := t.TempDir()
	
	// Create nested structure
	nestedDir := filepath.Join(tmpDir, "deep", "nested")
	os.MkdirAll(nestedDir, 0755)
	
	referenceContent := "# Deep Reference\nCheck shallow and notes"
	os.WriteFile(filepath.Join(tmpDir, "shallow.md"), []byte("Shallow Content"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "notes.md"), []byte("Notes Content"), 0644)
	os.WriteFile(filepath.Join(nestedDir, "deep.md"), []byte(referenceContent), 0644)

	files, err := pkg.Scan(tmpDir)
	if err != nil {
		t.Fatalf("Scan nested directory failed: %v", err)
	}

	if len(files) < 3 {
		t.Errorf("Expected at least 3 files in nested structure, got %d", len(files))
	}

	refs, _ := pkg.FindLinks(files, pkg.DefaultSearchConfig())
	if len(refs) == 0 {
		t.Error("Expected file with links in deep.md")
	}
}

func TestIntegrationFindLinksNoChanges(t *testing.T) {
	tmpDir := t.TempDir()
	
	// Create structure with no linkable content
os.WriteFile(filepath.Join(tmpDir, "README.md"), []byte("# Simple File\nJust text here"), 0644)

	files, _ := pkg.Scan(tmpDir)
	refs, _ := pkg.FindLinks(files, pkg.DefaultSearchConfig())

	if len(refs) != 0 {
		t.Errorf("Expected no files with links when content has no references")
	}
}

func TestIntegrationMultipleFiles(t *testing.T) {
	tmpDir := t.TempDir()

	// Reference files
	os.WriteFile(filepath.Join(tmpDir, "alpha.txt"), []byte("Alpha Data"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "beta.md"), []byte("Beta Documentation"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "config.cfg"), []byte("# Config\nUse alpha and beta"), 0644)

	// Files with references to them
	references := "# References\nSee Alpha Beta"
	os.WriteFile(filepath.Join(tmpDir, "docs.md"), []byte(references), 0644)

	files, _ := pkg.Scan(tmpDir)
if len(files) == 0 {
		t.Error("No files found")
	}

	refs, _ := pkg.FindLinks(files, pkg.DefaultSearchConfig())
	if len(refs) == 0 {
		t.Error("Expected at least one file with links")
	}

	contentStr := string(refs[0].Content)
	if !strings.Contains(contentStr, "[[beta]]") && !strings.Contains(contentStr, "[[alpha]]") {
		t.Errorf("Expected [[alpha]] and/or [[beta]] in content: %s", contentStr)
	}
}

func TestIntegrationWriteChanges(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "output.md")
	
	replacement := []byte("# New content\nAfter replacement")
	pkg.DryRun = false
	defer func() { pkg.DryRun = pkg.DryRun }()
	
	err := pkg.WriteFile(pkg.DryRun, tmpFile, replacement)
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	content, _ := os.ReadFile(tmpFile)
	if string(content) != "# New content\nAfter replacement" {
		t.Error("Content not written")
	}
}

func TestIntegrationCompleteWorkflow(t *testing.T) {
	tmpDir := t.TempDir()
	
	// Setup test files representing a mini-vault
	os.Mkdir(filepath.Join(tmpDir, "pages"), 0755)
	
	mainContent := "# Main Page\nLinks to About and Settings"
	os.WriteFile(filepath.Join(tmpDir, "main.md"), []byte(mainContent), 0644)
	os.WriteFile(filepath.Join(tmpDir, "about.md"), []byte("About Us"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "settings.md"), []byte("Settings Panel"), 0644)
	
	// Deep nested file
	nestedContent := "# Nested\nCheck Main About Settings"
	os.WriteFile(filepath.Join(tmpDir, "pages", "docs.md"), []byte(nestedContent), 0644)

	files, _ := pkg.Scan(tmpDir)
	if len(files) < 4 {
		t.Errorf("Expected at least 4 files in workflow test")
	}

	refs, err := pkg.FindLinks(files, pkg.DefaultSearchConfig())
	if err != nil {
		t.Fatalf("FindLinks failed: %v", err)
	}

	if len(refs) == 0 {
		t.Error("Expected multiple files with links")
	}
	
	for _, ref := range refs {
		contentStr := string(ref.Content)
		if strings.Contains(contentStr, "[[main]]") {
			break
		}
	}
}

func TestIntegrationScanWithHiddenFiles(t *testing.T) {
	tmpDir := t.TempDir()

	// Hidden directory should be skipped
	os.Mkdir(filepath.Join(tmpDir, ".git"), 0755)
	os.WriteFile(filepath.Join(tmpDir, ".git", "config"), []byte("[core]"), 0644)

	// Create visible files
	os.WriteFile(filepath.Join(tmpDir, "public.md"), []byte("Public Content"), 0644)

	files, err := pkg.Scan(tmpDir)
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	// Verify no hidden files were included
	for _, f := range files {
		baseName := filepath.Base(f.Path)
		if strings.HasPrefix(baseName, ".") {
			t.Errorf("Hidden file was included: %s", baseName)
		}
	}
}
