# ObsidianLinker

A Go tool that automatically adds `[[filename]]` wiki-style links to file references in an Obsidian vault.

## What it does

- Scans through all files in a directory structure
- Identifies references to other files (e.g., "see my-note.md")
- Replaces raw filename references with `[[filename]]` format

## Usage

```bash
# Scan current directory (dry-run by default)
cd obsidian-linker && go run .

# Scan a specific vault path
cd obsidian-linker && go run . -r /path/to/vault

# Apply changes to files
go run . -r /path/to/vault --apply

# Exclude dates from being linked
go run . -r /path/to/vault --exclude-dates

# Exclude custom date pattern
go run . -r /path/to/vault --exclude-dates --date-pattern "\d{4}/\d{2}/\d{2}"
```

## Options

- `-r <dir>`: Directory to scan (default: current directory)
- `--apply`: Actually write the modified files (default: dry-run)
- `--exclude-dates`: Skip linking dates in filenames (e.g., `2026-07-17`)
- `--date-pattern <regex>`: Custom regex pattern for dates (default: `YYYY-MM-DD`)

## Output

The tool prints:
- "Scan completed with X links detected" followed by a list of converted `[[filename]]` links (up to 5 shown)
- Use `--apply` to actually write the modified files

## Requirements

- Go 1.21+
- Access read/write permissions on target directory
