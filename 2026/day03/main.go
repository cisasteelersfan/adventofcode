package main

import (
	"flag"
	"fmt"
	"os"

	"adventofcode-2026/shared"
)

var cols int
var rows int

func toflat(r, c int) int {
	if r < 0 || c < 0 || r >= rows || c >= cols {
		return -1
	}
	return cols*r + c
}

func part1(lines []string) int {
	ans := 0
	m := make(map[int]bool)
	cols = len(lines[0])
	for row := range lines {
		for col, r := range lines[row] {
			if r == '#' {
				m[toflat(row, col)] = true
			}
		}
	}
	for row := range lines {
		for col, r := range lines[row] {
			if r == '#' { // looking for squares starting with this upper left
				for sidelen := 1; sidelen < cols-col+1; sidelen++ {
					if m[toflat(row, col+sidelen)] && m[toflat(row+sidelen, col)] && m[toflat(row+sidelen, col+sidelen)] {
						ans++
					}
				}
			}
		}
	}
	// not 65
	return ans
}

func part2(lines []string) int {
	ans := 0
	m := make(map[int]bool)
	rows = len(lines)
	cols = len(lines[0])
	for row := range lines {
		for col, r := range lines[row] {
			if r == '#' {
				m[toflat(row, col)] = true
			}
		}
	}
	for row := range lines {
		for col, r := range lines[row] {
			if r == '#' { // looking for squares starting with this upper left
				for sidelen := 1; sidelen < cols-col+1; sidelen++ {
					if m[toflat(row, col+sidelen)] && m[toflat(row+sidelen, col)] && m[toflat(row+sidelen, col+sidelen)] {
						ans++
					}
					// check for rotations.
					// for side length of 1, 1 possible rotation
					// side lenth of 2, 2; 3, 3; and so on.
				}
				for sidelen := 1; sidelen < cols; sidelen++ {
					for rot := 1; rot < sidelen; rot++ {
						a, b := rot, sidelen-rot
						// 2 nums are: a:(rot), b:(sidelen-rot)
						// 3pt: (row+a, col+b), (row+a+b, col+b-a), (row+b, col-a)
						if m[toflat(row+a, col+b)] && m[toflat(row+a+b, col+b-a)] && m[toflat(row+b, col-a)] {
							ans++
						}
					}
				}
			}
		}
	}
	return ans
}

func main() {
	part := flag.Int("part", 1, "which part to run: 1 or 2")
	input := flag.String("input", "day03/input.txt", "path to input file")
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
