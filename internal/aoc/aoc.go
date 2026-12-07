package aoc

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ReadInput reads the sibling "input" file next to the calling Go source file.
func ReadInput() string {
	_, file, _, ok := runtime.Caller(1)
	if !ok {
		panic("aoc: failed to determine caller path")
	}
	path := filepath.Join(filepath.Dir(file), "input")
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read %s: %v\n", path, err)
		os.Exit(1)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

// Check prints got and exits with an error if got does not match want.
func Check[T comparable](got, want T) {
	fmt.Println(got)
	if got != want {
		fmt.Fprintf(os.Stderr, "Expected %v, got %v\n", want, got)
		os.Exit(1)
	}
}
