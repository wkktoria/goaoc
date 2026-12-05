package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/wkktoria/goaoc/internal/input"
)

const inputPath = "2026/day04/input.txt"

func main() {
	lines, err := input.Lines(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read input: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Part 1:", solvePart1(lines))
	fmt.Println("Part 2:", solvePart2(lines))
}

func solvePart1(lines []string) int {
	count := 0

	for _, line := range lines {
		count += findPatternLength(line)
	}

	return count
}

func solvePart2(lines []string) int {
	longLine := strings.Join(lines, "")
	return findPatternLength(longLine)
}

func findPatternLength(line string) int {
	for i := 1; i < len(line); i++ {
		check := make([]byte, 0, i)
		incorrect := false

		for c := 0; c < len(line); c++ {
			current := line[c]

			if len(check) < i {
				check = append(check, current)
				continue
			}

			index := c % i

			if check[index] == '?' {
				check[index] = current
				continue
			}

			if current == '?' {
				continue
			}

			if current != check[index] {
				incorrect = true
				break
			}
		}

		if !incorrect {
			return i
		}
	}

	return len(line)
}
