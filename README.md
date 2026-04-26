# hashlist

A small command-line tool written in Go that scans a directory, computes the SHA-256 hash of every file, and saves the results to a timestamped text file in that same directory.

## What it does

1. Reads all files in a target directory (top-level only, no recursion into subdirectories)
2. Computes the SHA-256 hash of each file
3. Writes a report file named `hashlist_YYYYMMDD_HHMMSS.txt` into that directory

Each run creates a new, uniquely named report so previous results are never overwritten.

## Output format

```
Generated: 2026-04-26 16:45:00

fcad2fa1f7c84b3eacb070717dd71e732f22008132826e1c92d8edc21942a56d  go.mod
4ca630e83a91cbb829bddd5d43d1b48e145c70196af1a838cbdc115409b20bee  photo.jpg
7ec2ab4a265c2ec7a7a6f3b48368f1e4b126238bb02d52665f19b5cc87374ef4  main.go
```

The header line shows when the snapshot was taken. Each subsequent line contains a 64-character SHA-256 hex digest followed by two spaces and the filename.

## Requirements

- [Go](https://go.dev/dl/) 1.22 or later
- No external dependencies — uses the Go standard library only

## Build

```bash
git clone <this-repo>
cd hashlist
go build -o hashlist .
```

## Usage

```bash
# Hash files in the current directory (writes a report file)
./hashlist

# Hash files in a specific directory (writes a report file)
./hashlist /path/to/folder

# Print results to the screen instead of writing a file
./hashlist -screen

# Print results to the screen for a specific directory
./hashlist -screen /path/to/folder
```

You can also run without building first:

```bash
go run main.go -screen /path/to/folder
```

### Flags

| Flag | Description |
|------|-------------|
| `-screen` | Print results to the terminal instead of writing a file |

## Verifying hashes later

The output file uses the same two-space format as the standard `sha256sum` tool, so you can re-verify files at any time:

```bash
# Run from inside the directory that was hashed
sha256sum -c hashlist_20260426_164500.txt
```

Any file that has changed since the snapshot was taken will be reported as a mismatch.

## Use cases

- Confirming that files were not altered during a transfer or backup
- Creating a point-in-time snapshot of a folder's contents before making changes
- Auditing file integrity over time by comparing multiple snapshot files
