// hashlist scans a directory and writes the SHA-256 hash of every file to a
// timestamped text file in that same directory. Pass -screen to print to the
// terminal instead of writing a file.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

func main() {
	// -screen flag: when set, output is printed to the terminal instead of
	// being written to a file. No file is created in this mode.
	screenMode := flag.Bool("screen", false, "print results to the screen instead of writing a file")
	flag.Parse()

	// Capture the current time once; used for both the output filename and the
	// header line inside the file so they always match.
	now := time.Now()

	// After flag.Parse(), any remaining non-flag arguments are the positional
	// args. The first one (if present) is the target directory.
	dir := "."
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}

	// Convert the path to an absolute path so the output file always shows a
	// full, unambiguous location regardless of how the program was invoked.
	absDir, err := filepath.Abs(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error resolving path: %v\n", err)
		os.Exit(1)
	}

	// Confirm the path exists and is actually a directory (not a file).
	info, err := os.Stat(absDir)
	if err != nil || !info.IsDir() {
		fmt.Fprintf(os.Stderr, "not a valid directory: %s\n", absDir)
		os.Exit(1)
	}

	// Read all entries in the directory. os.ReadDir returns them sorted
	// alphabetically, which gives us a deterministic, easy-to-read output.
	entries, err := os.ReadDir(absDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading directory: %v\n", err)
		os.Exit(1)
	}

	// Decide where output goes: stdout (screen mode) or a new timestamped file.
	var out *os.File
	var outputName string

	if *screenMode {
		// In screen mode we write directly to stdout; no file is created.
		out = os.Stdout
	} else {
		// Build the output filename with a timestamp so each run produces a unique
		// file and previous results are never overwritten.
		// Example: hashlist_20260426_164500.txt
		outputName = "hashlist_" + now.Format("20060102_150405") + ".txt"
		outputPath := filepath.Join(absDir, outputName)

		// Create the output file. If this fails (e.g. permission denied) there is
		// nothing useful we can do, so we exit immediately.
		out, err = os.Create(outputPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error creating output file: %v\n", err)
			os.Exit(1)
		}
		defer out.Close()
	}

	// Write a human-readable header so it's clear when the snapshot was taken.
	fmt.Fprintf(out, "Generated: %s\n\n", now.Format("2006-01-02 15:04:05"))

	// Loop over every entry in the directory and hash each file.
	for _, entry := range entries {
		// Skip subdirectories — we only hash files in the top-level directory.
		// Also skip the output file we just created so it doesn't hash itself.
		if entry.IsDir() || entry.Name() == outputName {
			continue
		}

		filePath := filepath.Join(absDir, entry.Name())
		hash, err := hashFile(filePath)
		if err != nil {
			// A single unreadable file should not abort the whole run. Record
			// the error inline so the output still documents every entry.
			fmt.Fprintf(out, "ERROR: %s: %v\n", entry.Name(), err)
			continue
		}

		// Write one line per file using two spaces between the hash and the
		// filename — the same format used by the standard sha256sum tool, which
		// means this file can be verified later with: sha256sum -c hashlist_*.txt
		fmt.Fprintf(out, "%s  %s\n", hash, entry.Name())
	}

	// In file mode, confirm where the report was saved. In screen mode the
	// results are already visible so no confirmation message is needed.
	if !*screenMode {
		fmt.Printf("Written: %s\n", filepath.Join(absDir, outputName))
	}
}

// hashFile opens a file, streams its contents through a SHA-256 hasher, and
// returns the result as a lowercase hex string. Streaming with io.Copy means
// the file is never fully loaded into memory, so large files are handled safely.
func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	// Sum(nil) finalises the hash and returns the raw 32-byte digest.
	// EncodeToString converts those bytes to the familiar 64-character hex string.
	return hex.EncodeToString(h.Sum(nil)), nil
}
