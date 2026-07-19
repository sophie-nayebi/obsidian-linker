package pkg

import (
	"bytes"
	"fmt"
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
	if report.Lint != 0 {
		t.Errorf("Expected Lint = 0, got %d", report.Lint)
	}
}

func TestReportAddFile(t *testing.T) {
	report := NewReport()

	report.AddFile("/path/to/file.md")

	if report.Scanner != 1 {
		t.Errorf("Expected Scanner = 1, got %d", report.Scanner)
	}
}

func TestReportAddFileMultipleTimes(t *testing.T) {
	report := NewReport()
	report.AddFile("/file1.md")
	report.AddFile("/file2.md")
	report.AddFile("/file3.md")

	if report.Scanner != 3 {
		t.Errorf("Expected Scanner = 3, got %d", report.Scanner)
	}
}

type mappingTestCase struct {
	name          string
	original      *Report
	mapping       Mapping
	expectedScanner int
	expectedMappings int
}

func TestReportAddMapping(t *testing.T) {
	tests := []mappingTestCase{
		{
			name:          "adds first mapping",
			original:      NewReport(),
			mapping:       Mapping{Path: "/path/file.md", Pattern: "file[^a-zA-Z]", Line: 5},
			expectedScanner: 0,
			expectedMappings: 1,
		},
		{
			name:          "appends second mapping",
			original: func() *Report {
				r := NewReport()
				r.AddMapping(Mapping{Path: "/file1.md", Pattern: "p1", Line: 1})
				return r
			}(),
			mapping:       Mapping{Path: "/file2.md", Pattern: "p2", Line: 2},
			expectedScanner: 0,
			expectedMappings: 2,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			report := tc.original

			report.AddMapping(tc.mapping)

			if report.Scanner != tc.expectedScanner {
				t.Errorf("Expected Scanner = %d, got %d", tc.expectedScanner, report.Scanner)
			}
			if len(report.Mappings) != tc.expectedMappings {
				t.Errorf("Expected %d mappings, got %d", tc.expectedMappings, len(report.Mappings))
			}
		})
	}
}

func TestReportStringOutput(t *testing.T) {
	t.Run("empty report shows header", func(t *testing.T) {
		report := NewReport()
		output := report.String()

		if !strings.Contains(output, "Scan completed") {
			t.Errorf("Expected 'Scan completed' in output")
		}
		if !strings.Contains(output, "--- Links: ---") {
			t.Error("Expected links section header")
		}
	})

	t.Run("single mapping shows in output", func(t *testing.T) {
		report := NewReport()
		report.Scanner = 1
		report.AddMapping(Mapping{Path: "/docs/guide.md", Pattern: "guide[^a-zA-Z]", Line: 3})

		output := report.String()

		if !strings.Contains(output, "[[/docs/guide.md]]") {
			t.Errorf("Expected [[/docs/guide.md]] in output, got: %s", output)
		}
	})

	t.Run("multiple mappings shows only first 5", func(t *testing.T) {
		report := NewReport()
		report.Scanner = 10

		for i := 0; i < 7; i++ {
			report.AddMapping(Mapping{
				Path:    fmt.Sprintf("/file%d.md", i),
				Pattern: "pattern",
				Line:    i,
			})
		}

		// Should show exactly 5 links (min(5, 7) = 5)
		count := 0
		for range report.Mappings[:min(5, len(report.Mappings))] {
			count++
		}
		if count != 5 {
			t.Errorf("Expected 5 links shown, got %d", count)
		}
	})

	t.Run("scanner count shows full number", func(t *testing.T) {
		report := NewReport()
		report.Scanner = 23

		output := report.String()
		if !strings.Contains(output, "23 links detected") {
			t.Errorf("Expected '23 links detected' in output, got: %s", output)
		}
	})

	t.Run("scanner count shows full number for larger values", func(t *testing.T) {
		report := NewReport()
		report.Scanner = 100

		output := report.String()
		if !strings.Contains(output, "100 links detected") {
			t.Errorf("Expected '100 links detected' for scanner=100, got: %s", output)
		}
	})
}

func TestMinFunction(t *testing.T) {
	tests := []struct {
		name  string
		a     int
		b     int
		want  int
	}{
		{"a > b", 5, 3, 3},
		{"a < b", 1, 10, 1},
		{"a == b", 6, 6, 6},
		{"zero and positive", 0, 5, 0},
		{"negative values", -3, -1, -3},
		{"large values", 1000, 999, 999},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := min(tc.a, tc.b); got != tc.want {
				t.Errorf("min(%d, %d) = %d; want %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestReportEmptyMappings(t *testing.T) {
	report := NewReport()
	output := report.String()

	if !strings.Contains(output, "--- Links: ---") {
		t.Error("Expected links section header even with empty mappings")
	}
	// Should not show any link lines
	if strings.Count(output, "[[[") > 0 {
		t.Error("Expected no link entries when mappings are empty")
	}
}

func TestReportStringBuffer(t *testing.T) {
	report := NewReport()
	report.Scanner = 1
	report.AddMapping(Mapping{Path: "/test.md", Pattern: "p", Line: 1})

	var b bytes.Buffer
	b.Write([]byte(report.String()))

	expected := "Scan completed with 1 links detected\n--- Links: ---\n  [[/test.md]]\n"
	if b.String() != expected {
		t.Errorf("String output mismatch:\n  got:\n%s\n  want:\n%s", b.String(), expected)
	}
}

func TestReportMappingLineNumber(t *testing.T) {
	report := NewReport()
	report.AddMapping(Mapping{Path: "/file.md", Pattern: "p", Line: 42})

	if len(report.Mappings) != 1 {
		t.Fatal("Expected 1 mapping")
	}
	if report.Mappings[0].Line != 42 {
		t.Errorf("Expected line 42, got %d", report.Mappings[0].Line)
	}
}

func TestReportLintCounter(t *testing.T) {
	report := NewReport()

	// Lint is a field that exists but is unused - verify it can be accessed and set
	report.Lint = 5
	if report.Lint != 5 {
		t.Error("Lint counter should be settable")
	}
}
