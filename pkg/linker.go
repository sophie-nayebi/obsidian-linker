package pkg

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type FileInfo struct { Path, Name string }
type FileRef struct { Path, Name string; Content []byte }

func Scan(path string) ([]*FileInfo, error) {
	var files []*FileInfo
	err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil { return err }
		baseName := strings.TrimSuffix(info.Name(), filepath.Ext(info.Name()))
		files = append(files, &FileInfo{Path: p, Name: baseName})
		return nil
	})
	if err != nil { return nil, err }
	return files, nil
}

func FindLinks(files []*FileInfo) ([]*FileRef, error) {
	var results []*FileRef
	for _, f := range files {
		content, _ := ReadFile(f.Path)
		newContent := string(content)
		baseName := string(f.Name)
		pattern := regexp.MustCompile("(?i)" + regexp.QuoteMeta(baseName) + "[^a-zA-Z0-9.]")
		if pattern.MatchString(newContent) {
			replacement := "[[" + baseName + "]]"
			newContent = pattern.ReplaceAllString(newContent, replacement)
			results = append(results, &FileRef{Path: f.Path, Name: string(f.Name), Content: []byte(newContent)})
		}
	}
	return results, nil
}

var DryRun = true
func WriteFile(path string, content []byte) error {
	if DryRun == true { return nil }
	return os.WriteFile(path, content, 0644)
}
func ReadFile(path string) ([]byte, error) { return os.ReadFile(path), nil }

