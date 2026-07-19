# ObsidianLinker

A Go CLI tool that automatically converts raw filename references into Obsidian wiki-style `[[filename]]` links throughout your vault.

> Scan: `"see my-note"` → Link: `[[my-note]]`

## What It Does

- **Scans** all files recursively through your vault directory
- **Detects** references to other files (e.g., `"see my-note"` when `my-note.md` exists)
- **Replaces** raw filename mentions with `[[filename]]` format that Obsidian understands

## Usage

```bash
# Scan current directory (dry-run by default)
go run .

# Scan a specific vault path
go run . -r /path/to/vault

# Apply changes to files
go run . -r /path/to/vault --apply

# Exclude date-based filenames from linking
go run . -r /path/to/vault --exclude-dates

# Use custom date pattern (regex)
go run . -r /path/to/vault --exclude-dates --date-pattern "\d{4}-\d{2}-\d{2}"
```

## Options

| Flag | Description |
|---|---|
| `-r <dir>` | Directory to scan. Defaults to current directory (`.`) |
| `--apply` | Write changes to files. Default is dry-run (no changes) |
| `--exclude-dates` | Skip linking filenames that match a date pattern |
| `--date-pattern <regex>` | Custom regex for date exclusion (default: `YYYY-MM-DD`) |

## How It Works

```
┌─────────────────────────────────────────────────┐
│ 1. Scan                                          │
│    • Walk the target directory recursively       │
│    • Skip hidden files & directories (`.git`, etc.) │
│    • Collect all file names (without extensions) │
│    • Return list of FileInfo{Path, Name}         │
├─────────────────────────────────────────────────┤
│ 2. Find Links                                    │
│    • Read each file's content                   │
│    • Skip date-matched filenames (if enabled)    │
│    • Search for case-insensitive filename refs   │
│    • Wrap matches in [[filename]]               │
│    • Return list of FileRef{Path, Content}       │
├─────────────────────────────────────────────────┤
│ 3. Report or Write                               │
│    • Report: Print summary (links found + preview)│
│    • Apply:  Write modified content to disk     │
└─────────────────────────────────────────────────┘
```

**Example flow:**

```
my-vault/
├── main.md          ← contains "see about and settings"
├── about.md         ← reference target
├── settings.md      ← reference target
└── notes/
    └── tips.md      ← reference target

# Run with --apply
go run . -r my-vault --apply

# main.md now contains:
# see [[about]] and [[settings]]
```

## Output

The tool prints a scan summary:

```
Scan completed with 5 links detected
--- Links: ---
  [[about]]
  [[settings]]
  [[tips]]
```

Only the first 5 links are shown in the preview. Use `--apply` to persist changes.

## Requirements

- Go 1.21+
- Read/write access to the target vault directory

## Building

```bash
make build   # Build a Linux binary
make install # Build and place binary in current dir
make run     # Run with default settings
```

**Cross-compilation is supported** (e.g., for Linux on macOS via `GOOS=linux`).

## Makefile Reference

| Target | Description |
|---|---|
| `init` | Run `go mod tidy` |
| `build` | Build a Linux binary (`obsidian-linker`) |
| `install` | Same as `build` |
| `run` | Run the tool in dry-run mode |
| `lint` | Check formatting issues with `gofmt -l` |
| `format` | Auto-fix formatting issues |
| `test` | Run all tests with verbose output |
| `fuzz` | Run all fuzz tests (5s each) |
| `help` | Show this help table |

## Testing

```bash
# Run all tests
make test

# Run with race detection
go test -race ./...

# Run with coverage report
go test -coverprofile=coverage.out
go tool cover -html=coverage.out

# Run fuzz tests
make fuzz
```

### Test Coverage

| Package | Coverage |
|---|---|
| `pkg/` | 98.1% |
| `cmd/integration/` | N/A (no statements) |
|

### Test Strategy

- **Table-driven tests** using `t.Run()` for parametrized scenarios
- **Edge cases**: Unicode filenames, hidden files/directories, date patterns, special characters, whitespace handling
- **Integration tests** against real temporary directories to verify end-to-end workflows
- **Fuzz tests** for mutation-based fuzzing with Go's built-in testing package

### Fuzz Testing

Fuzz tests run on all `pkg` functions to catch edge cases from random/mutated input:

| Fuzz Test | Target Function | Coverage |
|---|---|---|
| `FuzzFindLinksCore` | `FindLinks()` — core regex matching & string replacement | Critical |
| `FuzzFindLinksConfig` | `FindLinks()` — date pattern configurations | Medium |
| `FuzzScan` | `Scan()` — directory walking with hidden files | Medium |
| `FuzzReportString` | `Report.String()` — output formatting | Low |
| `FuzzReportAddFile` | `Report.AddFile()` — file tracking | Low |
| `FuzzReportAddMapping` | `Report.AddMapping()` — mapping accumulation | Low |
| `FuzzDefaultConfig` | `DefaultConfig()` — config generation | Low |

**Run a single fuzz test:**
```bash
go test -fuzztime=30s ./pkg/ -run FuzzFindLinksCore
```

**Run all fuzzers (5s each via Makefile):**
```bash
make fuzz
```

### Test File Structure

| File | Purpose |
|---|---|
| `pkg/fuzz_test.go` | 7 fuzz tests with seed data for all pkg functions |
| `pkg/linker_test.go` | `Scan()`, `FindLinks()`, `WriteFile()`, `DefaultConfig()` |
| `pkg/reporter_test.go` | `Report`, `Mapping`, string formatting |
| `cmd/integration/integration_test.go` | End-to-end workflows (nested dirs, multiple files, complete workflow) |
| `cmd/integration/test_apply_test.go` | File write operations |

### Fuzz Test Notes

- Seed data covers: Unicode, spaces, empty strings, control characters, regex metacharacters, date patterns
- Invalid UTF-8 bytes are detected and replaced with underscores to prevent `regexp.MustCompile` panics
- Each fuzzer includes a `sanitize` helper for fuzz-compatible byte→string conversion

## Integration Tests

The integration test suite validates real-world vault scenarios:

- `TestIntegrationScanAndFindLinks` — Basic link detection across flat directories
- `TestIntegrationNestedDirectories` — Recursive scanning into deep subdirectories
- `TestIntegrationFindLinksNoChanges` — Files with no references are skipped
- `TestIntegrationMultipleFiles` — Multiple reference targets in one file
- `TestIntegrationWriteChanges` — Writing modified content to disk
- `TestIntegrationCompleteWorkflow` — Full scan → find → verify cycle
- `TestIntegrationScanWithHiddenFiles` — Hidden directories (`.git`) are excluded

## License

MIT
