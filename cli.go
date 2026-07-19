package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/obsidian-linker/obsidian-linker/pkg"
)

func main() {
	var rootPath string
	var apply bool

	args := os.Args[1:]
	for i, arg := range args {
		if arg == "-r" || arg == "--r" {
			if i+1 >= len(args) {
				fmt.Println("Usage: obsidian-linker [-r <directory>] [--apply]")
				os.Exit(1)
			}
			rootPath = args[i+1]
		} else if arg == "--apply" {
			apply = true
		} else if strings.HasPrefix(arg, "-") {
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

	if apply {
		pkg.DryRun = false
		for _, ref := range refs {
			err := pkg.WriteFile(pkg.DryRun, ref.Path, ref.Content)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", ref.Path, err)
				os.Exit(1)
			}
		}
	} else {
		pkg.DryRun = true
	}

	fmt.Print(report.String())
}
