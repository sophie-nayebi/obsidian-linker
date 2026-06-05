package pkg

import (
	"os"
	"path/filepath"
	"strings"
)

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

