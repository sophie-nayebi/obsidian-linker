package pkg

import "bytes"

type Report struct { Scanner int; Lint int; Mappings []Mapping }
type Mapping struct { Path, Pattern string; Line int }

func NewReport() *Report { return &Report{Mappings: make([]Mapping, 0)} }
func (r *Report) AddFile(path string) { r.AddPath(path) }
func (r *Report) AddMapping(m Mapping) { r.Mappings = append(r.Mappings, m) }

func (r *Report) String() string {
	var b bytes.Buffer
	b.WriteString("Scan completed with " + string(r.Scanner) + " links detected\n")
	b.WriteString("--- Links: ---\n")
	for _, m := range r.Mappings[:min(5, len(r.Mappings))] {
		b.WriteString("  [" + m.Path + "]\n    Pattern: " + m.Pattern + "\n")
		if m.Line > 0 { b.WriteString("    Line: " + string(m.Line) + "\n") }
	}
	return b.String()
}
func min(a, b int) int { if a < b { return a }; return b }

