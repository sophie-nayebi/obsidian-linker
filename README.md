# ObsidianLinker

A Go tool that automatically adds `[[]]` wiki-style links to file references in an Obsidian vault.

## What it does

- Scans through all files in a directory structure
- Identifies references to other files (e.g., "see my-note.md")  
- Replaces raw filename references with `[[filename]]` format

## Usage

```bash
# Basic usage - scan current directory
go run obsidian-linker/

# Scan a specific vault path
go run obsidian-linker/ /path/to/vault

# Dry run (preview changes without writing)
go run obsidian-linker/ /path/to/vault -dry-run

# Ignore specific files/globs
go run obsidian-linker/ /path/to/vault -ignore docs/archives
```

## Options

- `-path <dir>`: Directory to scan (default: current directory)
- `--dry-run`: Preview without modifying files
- `-ignore <glob>`: Comma-separated list of glob patterns to ignore (e.g., "docs/*,.cache")

## Output

The tool prints a summary of:
- Files found in the structure
- References detected to other files
- Any changes made (or preview in dry-run mode)

## Requirements

- Go 1.21+
- Access read/write permissions on target directory
