package pkg

import (
	"os"
	"strings"
	"testing"
)

func TestNewReport(t *testing.T) {
	report := NewReport()
	
	if report.Scanner != 0 {
		t.Errorf("Expected Scanner = 0, got %d", report.Scanner)
	}
	if len(report.Mappings) != 0 {
		t.Error("Expected empty Mappings slice")
	}
}

func TestReportAddFile(t *testing.T) {
	report := NewReport()
	
	initialCount := report.Scanner
	report.AddFile("/path/to/file.md")
	
	if report.Scanner != initialCount + 1 {
		t.Errorf("Expected Scanner = %d, got %d", initialCount+1, report.Scanner)
	}
}

func TestReportAddMapping(t *testing.T) {
	report := NewReport()
	mapping := Mapping{Path: "/path/file.md", Pattern: "file[^a-zA-Z]", Line: 5}
	
	report.AddMapping(mapping)
	
	if len(report.Mappings) != 1 {
		t.Errorf("Expected Mappings to grow")
	}
	
	if report.Mappings[0].Path != mapping.Path {
		t.Error("Mapping path mismatch")
	}
}

func TestReportStringOutput(t *testing.T) {
	report := &Report{
		Scanner: 2,
		Mappings: []Mapping{
			{Path: "/docs/guide.md", Pattern: "guide[^a-zA-Z]", Line: 3},
		},
	}
	
	output := report.String()
	if !strings.Contains(output, "Scan completed") {
		t.Errorf("Expected 'Scan completed' in output")
	}
	t.Logf("Output: %s", output)
}

func TestMinFunction(t *testing.T) {
	if min(5, 3) != 3 {
		t.Error("min(5, 3) should return 3")
	}
	if min(1, 10) != 1 {
		t.Error("min(1, 10) should return 1")
	}
	if min(6, 6) != 6 {
		t.Error("min(6, 6) should return 6")
	}
}

func TestReportEmptyMappings(t *testing.T) {
	report := NewReport()
	output := report.String()
	
	if !strings.Contains(output, "--- Links: ---") {
		t.Error("Expected links section header")
	}
}

func TestScanWithLinks(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(tmpDir+"/file.md", []byte("# File"), 0644)
	
	report := NewReport()
	report.Scanner = 1
	
	mapping := Mapping{Path: "/file.md", Pattern: "file[^a-zA-Z]", Line: 1}
	report.AddMapping(mapping)
	
	output := report.String()
	if !strings.Contains(output, "[/file.md]") {
		t.Errorf("Expected mapping path in output")
	}
}
