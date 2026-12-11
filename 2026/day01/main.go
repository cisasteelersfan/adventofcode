package main

import (
	"cmp"
	"flag"
	"fmt"
	"os"
	"slices"
	"strconv"

	"adventofcode-2026/shared"
)

func part1(lines []string) int {
	m := make(map[int]int)
	for _, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil {
			continue
		}
		m[n]++
	}
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(m[b], m[a])
	})
	return keys[0] * keys[1] * keys[2]
}

func part2(lines []string) int {
	m := make(map[int]int)
	for _, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil {
			continue
		}
		m[n]++
	}
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(m[a], m[b])
	})
	return keys[0] * keys[1] * keys[2]
}

func main() {
	part := flag.Int("part", 1, "which part to run: 1 or 2")
	input := flag.String("input", "day01/input.txt", "path to input file")
	flag.Parse()

	lines, err := shared.ReadLines(*input)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error reading input:", err)
		os.Exit(1)
	}

	var result int
	switch *part {
	case 1:
		result = part1(lines)
	case 2:
		result = part2(lines)
	default:
		fmt.Fprintln(os.Stderr, "invalid --part:", *part)
		os.Exit(1)
	}

	fmt.Println(result)
}
