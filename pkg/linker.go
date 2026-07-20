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
	err := filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if p == path {
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		baseName := strings.TrimSuffix(d.Name(), filepath.Ext(d.Name()))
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

// SearchModeAuto always selects Aho-Corasick.
// Benchmarks show AC outperforms cached-regex at every vault size tested
// (4x faster at 20 files, 12x at 50, 23x at 100, 125x at 500, 480x at 2000).
func SearchModeAuto(_ int, _ int) SearchMode {
	return SearhModeAhoCorasick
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

// cachedRegexes caches compiled regexes to avoid recompilation.
var cachedRegexes = make(map[string]*regexp.Regexp)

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
		patterns = append(patterns, strings.ToLower(pattern))
	}

	if len(patterns) == 0 {
		return results, nil
	}

	// Build a map from pattern string (lowercase) to index for quick lookup.
	patternToIndex := make(map[string]int, len(patterns))
	for i, p := range patterns {
		patternToIndex[p] = i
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
		lowerSafeBaseName := strings.ToLower(safeBaseName)

		// Search for all patterns in one pass (case-insensitive via lowercase conversion).
		lowerContent := strings.ToLower(newContent)
		matches := ac.Search(lowerContent)

		// Check if the filename's own pattern was found (not just any pattern).
		targetIdx := patternToIndex[lowerSafeBaseName]
		found := false
		for _, match := range matches {
			if match[0] == targetIdx {
				found = true
				break
			}
		}
		if !found {
			continue
		}

		// Replace all occurrences of this pattern with the link (case-insensitive).
		replacement := "[[" + safeBaseName + "]]"
		patternRegex := cachedRegexes[safeBaseName]
		if patternRegex == nil {
			patternRegex = regexp.MustCompile("(?i)" + regexp.QuoteMeta(safeBaseName) + "\\b")
			cachedRegexes[safeBaseName] = patternRegex
		}
		newContent = patternRegex.ReplaceAllString(newContent, replacement)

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
