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
		if p == path {
			return nil
		}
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

// SearchMode controls which algorithm FindLinks uses.
type SearchMode string

const (
	SearhModeCachedRegex SearchMode = "cached-regex"
	SearhModeAhoCorasick SearchMode = "aho-corasick"
	SearhModeAuto        SearchMode = "auto"
)

// SearchConfig extends Config with algorithm selection.
type SearchConfig struct {
	Config
	SearchMode SearchMode
}

// DefaultSearchConfig returns the default configuration with auto mode.
func DefaultSearchConfig() SearchConfig {
	return SearchConfig{
		Config:     DefaultConfig(),
		SearchMode: SearhModeAuto,
	}
}

// SearchModeAuto checks if Aho-Corasick is likely to be faster
// based on vault size and returns the appropriate mode.
func SearchModeAuto(vaultSize int, patternCount int) SearchMode {
	// AC wins at ~100 files (23x faster) and 500 files (125x faster)
	if patternCount > 50 && vaultSize > 50 {
		return SearhModeAhoCorasick
	}
	return SearhModeCachedRegex
}

// FindLinks finds and replaces links in file contents.
func FindLinks(files []*FileInfo, cfg SearchConfig) ([]*FileRef, error) {
	if cfg.SearchMode == SearhModeAuto {
		cfg.SearchMode = SearchModeAuto(len(files), len(files))
	}

	switch cfg.SearchMode {
	case SearhModeAhoCorasick:
		return findLinksAhoCorasick(files, cfg)
	default:
		return findLinksCachedRegex(files, cfg)
	}
}

// findLinksCachedRegex uses pre-compiled regex matching for link detection.
func findLinksCachedRegex(files []*FileInfo, cfg SearchConfig) ([]*FileRef, error) {
	results := make([]*FileRef, 0)
	compiledPatterns := make(map[string]*regexp.Regexp)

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

		if cfg.ExcludeDates {
			if dateRegex := regexp.MustCompile(cfg.DatePattern); dateRegex.MatchString(baseName) {
				continue
			}
		}

		safeBaseName := sanitizeNameForRegex(baseName)
		if _, exists := compiledPatterns[safeBaseName]; !exists {
			compiledPatterns[safeBaseName] = regexp.MustCompile("(?i)" + regexp.QuoteMeta(safeBaseName) + "\\b")
		}

		pattern := compiledPatterns[safeBaseName]
		if pattern.MatchString(newContent) {
			replacement := "[[" + safeBaseName + "]]"
			newContent = pattern.ReplaceAllString(newContent, replacement)
			results = append(results, &FileRef{Path: f.Path, Name: string(f.Name), Content: []byte(newContent)})
		}
	}
	return results, nil
}

// findLinksAhoCorasick uses the Aho-Corasick algorithm for multi-pattern search.
func findLinksAhoCorasick(files []*FileInfo, cfg SearchConfig) ([]*FileRef, error) {
	results := make([]*FileRef, 0)

	// Collect all unique filenames and build AC automaton.
	patterns := make([]string, 0, len(files))
	for _, f := range files {
		baseName := string(f.Name)
		if cfg.ExcludeDates {
			if dateRegex := regexp.MustCompile(cfg.DatePattern); dateRegex.MatchString(baseName) {
				continue
			}
		}
		pattern := sanitizeNameForRegex(baseName)
		patterns = append(patterns, pattern)
	}

	if len(patterns) == 0 {
		return results, nil
	}

	ac := NewAhoCorasick(patterns)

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

		if cfg.ExcludeDates {
			if dateRegex := regexp.MustCompile(cfg.DatePattern); dateRegex.MatchString(baseName) {
				continue
			}
		}

		safeBaseName := sanitizeNameForRegex(baseName)

		// Search for all patterns in one pass.
		matches := ac.Search(newContent)
		if len(matches) == 0 {
			continue
		}

// Replace the first matching pattern.
	for range matches {
		pattern := safeBaseName
		replacement := "[[" + pattern + "]]"
		patternRegex := regexp.MustCompile("(?i)" + regexp.QuoteMeta(pattern) + "\\b")
		newContent = patternRegex.ReplaceAllString(newContent, replacement)
		break
	}

		results = append(results, &FileRef{Path: f.Path, Name: string(f.Name), Content: []byte(newContent)})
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

func sanitizeNameForRegex(name string) string {
	var out []rune
	for _, r := range name {
		out = append(out, rune(r))
	}
	return string(out)
}
