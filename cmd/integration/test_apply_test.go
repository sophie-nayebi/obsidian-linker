package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	
	"github.com/obsidian-linker/obsidian-linker/pkg"
)

func TestApplyWritesFiles(t *testing.T) {
	tmpDir := t.TempDir()
	
	// Create a reference file
	os.WriteFile(filepath.Join(tmpDir, "ref.md"), []byte("Ref"), 0644)
	
	// Create a file that references it
	content := "# Test\nSee ref.md for more"
	os.WriteFile(filepath.Join(tmpDir, "test.md"), []byte(content), 0644)
	
	// Scan and find links
	files, _ := pkg.Scan(tmpDir)
	refs, _ := pkg.FindLinks(files, pkg.DefaultSearchConfig())
	if len(refs) == 0 {
		t.Fatal("No refs found")
	}
	
	// Verify file wasn't written yet (DryRun is true by default)
	_, err := os.ReadFile(filepath.Join(tmpDir, "test.md"))
	if err != nil {
		t.Fatal("File should exist before apply: ", err)
	}
	
	// Write the file
	pkg.DryRun = false
	defer func() { pkg.DryRun = pkg.DryRun }()
	err = pkg.WriteFile(pkg.DryRun, filepath.Join(tmpDir, "test.md"), refs[0].Content)
	if err != nil {
		t.Fatal("Write failed: ", err)
	}
	
	// Verify it was written
	newContent, err := os.ReadFile(filepath.Join(tmpDir, "test.md"))
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	
	contentStr := string(newContent)
	if !strings.Contains(contentStr, "[[ref]]") {
		t.Errorf("Expected [[ref]] in content, got: %s", contentStr)
	}
}
