// Package aocinput locates and reads puzzle inputs, which live on disk (and are not committed).
package aocinput

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Dir returns the directory of a solution, relative to the repository root.
func Dir(year, day int) string {
	return filepath.Join("solutions", fmt.Sprint(year), fmt.Sprintf("day%d", day))
}

// Path returns the location of the input file of a solution, relative to the repository root.
func Path(year, day int) string {
	return filepath.Join(Dir(year, day), "input.txt")
}

// Exists reports whether the input of the given year and day is present on disk.
func Exists(year, day int) bool {
	_, err := os.Stat(Path(year, day))
	return err == nil
}

// Load reads the input of the given year and day, relative to the repository root.
func Load(year, day int) (string, error) {
	data, err := os.ReadFile(Path(year, day))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// TB is the subset of testing.TB needed by Read.
type TB interface {
	Helper()
	Skipf(format string, args ...any)
	Fatalf(format string, args ...any)
}

// Read reads input.txt from the current directory, which is the package directory when running
// tests and benchmarks. The test is skipped when the input has not been fetched.
func Read(tb TB) string {
	tb.Helper()

	data, err := os.ReadFile("input.txt")
	if errors.Is(err, fs.ErrNotExist) {
		tb.Skipf("input.txt not found, run `aoc fetch` first")
	}
	if err != nil {
		tb.Fatalf("unable to read input.txt: %v", err)
	}
	return string(data)
}
