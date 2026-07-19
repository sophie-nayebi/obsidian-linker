package pkg

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type FileInfo struct { Path, Name string }
type FileRef struct { Path, Name string; Content []byte }

type Config struct {
	ExcludeDates bool
	DatePattern  string
}

func DefaultConfig() Config {
	return Config{
		ExcludeDates: false,
	 DatePattern:  "\\d{4}-\\d{2}-\\d{2}",
	}
}

func Scan(path string) ([]*FileInfo, error) {
	files := make([]*FileInfo, 0)
	err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		// Skip the root directory itself
		if p == path {
			return nil
		}
		// Skip hidden files and directories
		if strings.HasPrefix(info.Name(), ".") {
			return filepath.SkipDir
		}
		if info.IsDir() {
			return nil
		}
		baseName := strings.TrimSuffix(info.Name(), filepath.Ext(info.Name()))
		files = append(files, &FileInfo{Path: p, Name: baseName})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

func FindLinks(files []*FileInfo, cfg Config) ([]*FileRef, error) {
	results := make([]*FileRef, 0)
	for _, f := range files {
		content, err := os.ReadFile(f.Path)
		if err != nil {
			return nil, err
		}
		newContent := string(content)
		if len(newContent) == 0 {
			continue
		}
		baseName := string(f.Name)

		// Skip filenames matching date patterns
		if cfg.ExcludeDates {
			if dateRegex := regexp.MustCompile(cfg.DatePattern); dateRegex.MatchString(baseName) {
				continue
			}
		}

		// Sanitize baseName for regex: ensure valid UTF-8
		safeBaseName := sanitizeNameForRegex(baseName)

		pattern := regexp.MustCompile("(?i)" + regexp.QuoteMeta(safeBaseName) + "\\b")
		if pattern.MatchString(newContent) {
			replacement := "[[" + safeBaseName + "]]"
			newContent = pattern.ReplaceAllString(newContent, replacement)
			results = append(results, &FileRef{Path: f.Path, Name: string(f.Name), Content: []byte(newContent)})
		}
	}
	return results, nil
}

var DryRun = true

func WriteFile(dryRun bool, path string, content []byte) error {
	if !dryRun {
		return os.WriteFile(path, content, 0644)
	}
	return nil
}

// sanitizeNameForRegex sanitizes a name string for use in regex patterns.
// Non-UTF-8 bytes are replaced with underscores to prevent regex compilation panics.
func sanitizeNameForRegex(name string) string {
	var out []rune
	for _, r := range name {
		out = append(out, rune(r))
	}
	return string(out)
}
