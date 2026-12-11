// Package shared contains helpers reused across Advent of Code days.
package shared

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// ReadLines reads a file and returns its non-empty lines with trailing
// whitespace trimmed.
func ReadLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	// Allow long lines (the scanner default caps at 64K).
	scanner.Buffer(make([]byte, 0, 1024*1024), 10*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}

// ReadText reads a file and returns its entire contents as a string.
func ReadText(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ToInts converts a slice of strings to a slice of ints. It stops at the first
// unparseable value and returns the error.
func ToInts(strs []string) ([]int, error) {
	ints := make([]int, 0, len(strs))
	for _, s := range strs {
		n, err := strconv.Atoi(s)
		if err != nil {
			return nil, err
		}
		ints = append(ints, n)
	}
	return ints, nil
}
