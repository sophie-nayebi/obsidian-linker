package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/obsidian-linker/obsidian-linker/pkg"
)

func main() {
	var rootPath string
	
	for i, arg := range os.Args[1:] {
		if arg == "-r" || arg == "--r" {
			rootPath = os.Args[1+i+1]
		} else if strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--apply") {
			fmt.Println("Usage: obsidian-linker [-r <directory>] [--apply]")
			os.Exit(1)
		}
	}
	
	if rootPath == "" {
		rootPath = "."
	}
	
	report := pkg.NewReport()

	files, err := pkg.Scan(rootPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error scanning: %v\n", err)
		os.Exit(1)
	}

	refs, err := pkg.FindLinks(files)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error finding links: %v\n", err)
		os.Exit(1)
	}

	report.Scanner = len(refs)
	for _, ref := range refs {
		report.AddFile(ref.Path)
		mapping := pkg.Mapping{
			Path: ref.Path,
			Pattern: "subject",
		}
		report.AddMapping(mapping)
	}
	
	if pkg.DryRun {
		fmt.Println("Dry run enabled, no files were modified")
	} else {
		for _, ref := range refs {
			err := pkg.WriteFile(ref.Path, ref.Content)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", ref.Path, err)
				os.Exit(1)
			}
		}
	}
	
	fmt.Print(report.String())
}
