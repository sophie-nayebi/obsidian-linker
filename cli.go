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
	var excludeDates bool
	var datePattern string

	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-r", "--r":
			if i+1 >= len(args) {
				fmt.Println("Usage: obsidian-linker [-r <directory>] [--apply] [--exclude-dates] [--date-pattern <regex>]")
				os.Exit(1)
			}
			rootPath = args[i+1]
			i++
		case "--apply":
			apply = true
		case "--exclude-dates":
			excludeDates = true
		case "--date-pattern":
			if i+1 >= len(args) {
				fmt.Println("Usage: obsidian-linker [-r <directory>] [--apply] [--exclude-dates] [--date-pattern <regex>]")
				os.Exit(1)
			}
			datePattern = args[i+1]
			i++
		default:
			if strings.HasPrefix(args[i], "-") {
				fmt.Println("Usage: obsidian-linker [-r <directory>] [--apply] [--exclude-dates] [--date-pattern <regex>]")
				os.Exit(1)
			}
			fmt.Fprintf(os.Stderr, "Unknown file argument: %s\n", args[i])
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

	cfg := pkg.SearchConfig{Config: pkg.Config{ExcludeDates: excludeDates, DatePattern: datePattern}}
	if cfg.Config.DatePattern == "" {
		cfg.Config.DatePattern = "\\d{4}-\\d{2}-\\d{2}"
	}

	refs, err := pkg.FindLinks(files, cfg)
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
