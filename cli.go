package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func main() {
	var rootPath string
	
	for _, arg := range os.Args[1:] {
		if arg == "-r" && len(os.Args) > 2 {
			rootPath = os.Args[2]
		} else if strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--apply") {
			fmt.Println("Usage: obsidian-linker [-r <directory>]\nOptions: -r <path> | --apply")
			os.Exit(1)
		}
	}
	
	if rootPath == "" {
		rootPath = "."
	}
	
	results := make(map[string]string)

	path := filepath.Clean(rootPath)

	err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil { return err }
		
		// Skip hidden directories and dotfiles
		if strings.HasPrefix(info.Name(), ".") {
			return filepath.SkipDir
		}
		
		baseName := strings.TrimSuffix(info.Name(), filepath.Ext(info.Name()))
		
		content, _ := os.ReadFile(p)
		
		newContent := string(content)
		pattern := regexp.MustCompile("(?i)" + regexp.QuoteMeta(baseName) + "[^a-zA-Z0-9.]")
		
		if pattern.MatchString(newContent) {
			replacement := "[[" + baseName + "]]"
			newContent = pattern.ReplaceAllString(newContent, replacement)
			
			results[p] = newContent
		}
		
		return nil
	})
	
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error scanning: %v\n", err)
		os.Exit(1)
	}

	for path, content := range results {
		os.WriteFile(path, []byte(content), 0644)
	}
	
	fmt.Println("Scan completed with links converted")
}
