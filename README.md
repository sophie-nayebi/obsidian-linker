# ObsidianLinker

A Go tool that automatically adds `[[]]` wiki-style links to file references in an Obsidian vault.

## What it does

- Scans through all files in a directory structure
- Identifies references to other files (e.g., "see my-note.md")  
- Replaces raw filename references with `[[filename]]` format

## Usage

```bash
# Basic usage - scan current directory
cd obsidian-linker && go run .

# Scan a specific vault path
cd obsidian-linker && go run . -r /path/to/vault
```

## Options

- `-r <dir>`: Directory to scan (default: current directory)

## Output

The tool prints:
- "Scan completed with links converted" upon successful completion

## Requirements

- Go 1.21+
- Access read/write permissions on target directory
