package main

import (
	"flag"
	"fmt"
	"os"

	"adventofcode-2026/shared"
)

func iskey(s, key string) bool {
	if len(key) == 0 {
		return false
	}
	for i, r := range s {
		k := rune(key[i%len(key)])
		if k != r && r != '?' {
			return false
		}
	}
	return true
}

func minLen(s, key string, pos []rune) int {
	if len(s) == len(key) {
		return len(key)
	}
	if iskey(s, key) {
		return len(key)
	}
	ans := len(s)
	for _, r := range pos {
		m := minLen(s, key+string(r), pos)
		if m < ans {
			ans = m
		}
	}
	return ans
}

func getUniq(l string) []rune {
	r := []rune{}
	m := make(map[rune]bool)
	for _, s := range l {
		m[s] = true
	}
	for s := range m {
		r = append(r, s)
	}
	return r
}

func part1(lines []string) int {
	ans := 0
	for _, line := range lines {
		pos := getUniq(line)
		ans += minLen(line, "", pos)
	}
	return ans
}

func part2(lines []string) int {
	concat := ""
	for _, line := range lines {
		concat = concat + line
	}
	return minPeriod(concat)
}

func minPeriod(s string) int {
	// smallest L such that s[i] == key[i%L]
	n := len(s)
	for L := 1; L <= n; L++ {
		ok := true
		slot := make([]rune, L)
		for i, r := range []rune(s) {
			if r == '?' {
				continue
			}
			j := i % L
			if slot[j] == 0 {
				slot[j] = r
			} else if slot[j] != r {
				ok = false
				break
			}
		}
		if ok {
			return L
		}
	}
	return n
}

func main() {
	part := flag.Int("part", 1, "which part to run: 1 or 2")
	input := flag.String("input", "day04/input.txt", "path to input file")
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
