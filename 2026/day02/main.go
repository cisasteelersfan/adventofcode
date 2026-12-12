package main

import (
	"cmp"
	"flag"
	"fmt"
	"os"
	"slices"

	"adventofcode-2026/shared"
)

func convert(s rune) int {
	switch s {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	default:
		return 6
	}
}

func part1(prog string) int {
	ans := 0
	cur := 0 // r=0 o=1 y=2 g=3 b=4 v=5
	for _, r := range prog {
		num := convert(r)
		steps := 0
		if num > cur {
			steps = num - cur
		} else if num == cur {
			steps = 6
		} else {
			steps = num + 5 - cur + 1
		}
		ans += steps
		cur = num
	}
	return ans
}

func part2(line string) int {
	runes := []rune(line)
	// basically, sort in reverse
	slices.SortFunc(runes, func(a, b rune) int {
		if convert(a) == 0 {
			a = 0
		}
		if convert(b) == 0 {
			b = 0
		}
		return cmp.Compare(convert(b), convert(a))
	})
	return part1(string(runes))
}

func main() {
	part := flag.Int("part", 1, "which part to run: 1 or 2")
	input := flag.String("input", "day02/input.txt", "path to input file")
	flag.Parse()

	line, _ := shared.ReadText(*input)

	var result int
	switch *part {
	case 1:
		result = part1(line)
	case 2:
		result = part2(line)
	default:
		fmt.Fprintln(os.Stderr, "invalid --part:", *part)
		os.Exit(1)
	}

	fmt.Println(result)
}
